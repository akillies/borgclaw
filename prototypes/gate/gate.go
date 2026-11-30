// Prototype only: Gate core semantics for the v1 cut.
// OpenAI-compatible proxy with ledger, budget, kill switch, approval queue,
// and an owner/agent credential split. Stdlib only. Not production code.
package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Agent struct {
	Name      string   `json:"name"`
	Token     string   `json:"token"`
	BudgetTok int      `json:"budget_tokens"`
	Outbound  []string `json:"outbound"` // actions this agent may *request*
}

type Approval struct {
	ID, Agent, Action, Summary, Status string
	Created                            time.Time
}

type Gate struct {
	mu        sync.Mutex
	upstream  string
	ownerHash [32]byte
	agents    map[string]*Agent // by token
	used      map[string]int
	killed    bool
	approvals map[string]*Approval
	seq       int
	ledger    io.Writer
	prevHash  string
}

func NewGate(upstream, ownerToken string, agents []*Agent, ledger io.Writer) *Gate {
	g := &Gate{upstream: upstream, ownerHash: sha256.Sum256([]byte(ownerToken)),
		agents: map[string]*Agent{}, used: map[string]int{}, approvals: map[string]*Approval{}, ledger: ledger}
	for _, a := range agents {
		g.agents[a.Token] = a
	}
	return g
}

func bearer(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}

func (g *Gate) isOwner(r *http.Request) bool {
	h := sha256.Sum256([]byte(bearer(r)))
	return subtle.ConstantTimeCompare(h[:], g.ownerHash[:]) == 1
}

func (g *Gate) agent(r *http.Request) *Agent { return g.agents[bearer(r)] }

func (g *Gate) write(rec map[string]any) {
	rec["time"] = time.Now().UTC().Format(time.RFC3339)
	rec["prev_hash"] = g.prevHash
	b, _ := json.Marshal(rec)
	s := sha256.Sum256(b)
	g.prevHash = hex.EncodeToString(s[:8])
	g.ledger.Write(append(b, '\n'))
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":%q}`, msg)
}

func (g *Gate) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /v1/chat/completions", g.chat)
	m.HandleFunc("POST /api/approvals", g.requestApproval)
	m.HandleFunc("GET /api/approvals", g.listApprovals)
	m.HandleFunc("POST /api/approvals/{id}/{verdict}", g.decide)
	m.HandleFunc("POST /api/kill", g.kill)
	m.HandleFunc("POST /api/resume", g.resume)
	return m
}

func (g *Gate) chat(w http.ResponseWriter, r *http.Request) {
	a := g.agent(r)
	if a == nil {
		jsonErr(w, 401, "unknown agent")
		return
	}
	g.mu.Lock()
	if g.killed {
		g.write(map[string]any{"agent": a.Name, "kind": "chat", "result": "blocked_killed"})
		g.mu.Unlock()
		jsonErr(w, 503, "kill switch engaged")
		return
	}
	if g.used[a.Name] >= a.BudgetTok {
		g.write(map[string]any{"agent": a.Name, "kind": "chat", "result": "blocked_budget"})
		g.mu.Unlock()
		jsonErr(w, 429, "budget exhausted; agent paused")
		return
	}
	g.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	resp, err := http.Post(g.upstream+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		jsonErr(w, 502, "upstream unavailable")
		return
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Model string `json:"model"`
		Usage struct {
			Total int `json:"total_tokens"`
		} `json:"usage"`
	}
	json.Unmarshal(out, &parsed)
	g.mu.Lock()
	g.used[a.Name] += parsed.Usage.Total
	g.write(map[string]any{"agent": a.Name, "kind": "chat", "model": parsed.Model, "tokens": parsed.Usage.Total, "cost": 0, "result": resp.StatusCode})
	g.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(out)
}

// Agents may only REQUEST an outbound action; they can never decide it.
func (g *Gate) requestApproval(w http.ResponseWriter, r *http.Request) {
	a := g.agent(r)
	if a == nil {
		jsonErr(w, 401, "unknown agent")
		return
	}
	var req struct{ Action, Summary string }
	json.NewDecoder(r.Body).Decode(&req)
	allowed := false
	for _, x := range a.Outbound {
		allowed = allowed || x == req.Action
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !allowed {
		g.write(map[string]any{"agent": a.Name, "kind": "approval_request", "action": req.Action, "result": "denied_policy"})
		jsonErr(w, 403, "action not allowed for this agent")
		return
	}
	g.seq++
	id := fmt.Sprintf("ap-%d", g.seq)
	g.approvals[id] = &Approval{ID: id, Agent: a.Name, Action: req.Action, Summary: req.Summary, Status: "waiting", Created: time.Now()}
	g.write(map[string]any{"agent": a.Name, "kind": "approval_request", "action": req.Action, "approval_id": id, "result": "queued"})
	json.NewEncoder(w).Encode(map[string]string{"id": id, "status": "waiting"})
}

func (g *Gate) listApprovals(w http.ResponseWriter, r *http.Request) {
	if !g.isOwner(r) && g.agent(r) == nil {
		jsonErr(w, 401, "unauthorized")
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	list := []*Approval{}
	for _, a := range g.approvals {
		list = append(list, a)
	}
	json.NewEncoder(w).Encode(list)
}

func (g *Gate) decide(w http.ResponseWriter, r *http.Request) {
	if !g.isOwner(r) { // agent tokens can never approve
		g.mu.Lock()
		g.write(map[string]any{"kind": "approval_decision", "approval_id": r.PathValue("id"), "result": "rejected_not_owner"})
		g.mu.Unlock()
		jsonErr(w, 403, "owner credential required")
		return
	}
	v := r.PathValue("verdict")
	if v != "approve" && v != "reject" {
		jsonErr(w, 400, "verdict must be approve or reject")
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	ap := g.approvals[r.PathValue("id")]
	if ap == nil || ap.Status != "waiting" {
		jsonErr(w, 404, "no waiting approval with that id")
		return
	}
	ap.Status = v + "d"
	g.write(map[string]any{"kind": "approval_decision", "approval_id": ap.ID, "by": "owner", "result": ap.Status})
	json.NewEncoder(w).Encode(ap)
}

// Anyone authenticated may pull the kill switch (safe direction); only the owner may resume.
func (g *Gate) kill(w http.ResponseWriter, r *http.Request) {
	if !g.isOwner(r) && g.agent(r) == nil {
		jsonErr(w, 401, "unauthorized")
		return
	}
	g.mu.Lock()
	g.killed = true
	g.write(map[string]any{"kind": "kill", "result": "engaged"})
	g.mu.Unlock()
	w.Write([]byte(`{"killed":true}`))
}

func (g *Gate) resume(w http.ResponseWriter, r *http.Request) {
	if !g.isOwner(r) {
		jsonErr(w, 403, "owner credential required")
		return
	}
	g.mu.Lock()
	g.killed = false
	g.write(map[string]any{"kind": "resume", "by": "owner"})
	g.mu.Unlock()
	w.Write([]byte(`{"killed":false}`))
}

func main() {
	// Demo wiring only: real Gate reads tokens from a 0600 file owned by a dedicated user.
	up := os.Getenv("UPSTREAM")
	owner := os.Getenv("OWNER_TOKEN")
	if up == "" || owner == "" {
		fmt.Fprintln(os.Stderr, "set UPSTREAM and OWNER_TOKEN")
		os.Exit(2)
	}
	g := NewGate(up, owner, []*Agent{{Name: "demo-agent", Token: os.Getenv("AGENT_TOKEN"), BudgetTok: 100000, Outbound: []string{"email.draft"}}}, os.Stdout)
	http.ListenAndServe("127.0.0.1:4000", g.Handler())
}
