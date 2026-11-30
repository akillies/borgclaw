package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeModel() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"model":"tiny-4b","choices":[{"message":{"role":"assistant","content":"ok"}}],"usage":{"total_tokens":60}}`))
	}))
}

func setup(t *testing.T) (*httptest.Server, *bytes.Buffer) {
	up := fakeModel()
	t.Cleanup(up.Close)
	led := &bytes.Buffer{}
	g := NewGate(up.URL, "OWNER", []*Agent{{Name: "hermes", Token: "AGENT", BudgetTok: 100, Outbound: []string{"email.draft"}}}, led)
	s := httptest.NewServer(g.Handler())
	t.Cleanup(s.Close)
	return s, led
}

func do(t *testing.T, s *httptest.Server, method, path, tok, body string) int {
	req, _ := http.NewRequest(method, s.URL+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

const chatBody = `{"model":"tiny-4b","messages":[{"role":"user","content":"hi"}]}`

func TestDropInChatIsLedgered(t *testing.T) {
	s, led := setup(t)
	if c := do(t, s, "POST", "/v1/chat/completions", "AGENT", chatBody); c != 200 {
		t.Fatalf("chat %d", c)
	}
	if !strings.Contains(led.String(), `"tokens":60`) {
		t.Fatalf("ledger missing usage: %s", led)
	}
}

func TestUnknownAgentRejected(t *testing.T) {
	s, _ := setup(t)
	if c := do(t, s, "POST", "/v1/chat/completions", "nope", chatBody); c != 401 {
		t.Fatalf("want 401 got %d", c)
	}
}

func TestBudgetPausesAgent(t *testing.T) {
	s, led := setup(t)
	do(t, s, "POST", "/v1/chat/completions", "AGENT", chatBody) // 60
	do(t, s, "POST", "/v1/chat/completions", "AGENT", chatBody) // 120 >= 100
	if c := do(t, s, "POST", "/v1/chat/completions", "AGENT", chatBody); c != 429 {
		t.Fatalf("want 429 got %d", c)
	}
	if !strings.Contains(led.String(), "blocked_budget") {
		t.Fatal("budget block not ledgered")
	}
}

func TestAgentCannotApproveItsOwnRequest(t *testing.T) {
	s, led := setup(t)
	req, _ := http.NewRequest("POST", s.URL+"/api/approvals", strings.NewReader(`{"Action":"email.draft","Summary":"reply to fixture thread"}`))
	req.Header.Set("Authorization", "Bearer AGENT")
	resp, _ := http.DefaultClient.Do(req)
	var out map[string]string
	json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if c := do(t, s, "POST", "/api/approvals/"+out["id"]+"/approve", "AGENT", ""); c != 403 {
		t.Fatalf("agent approved its own request: %d", c)
	}
	if c := do(t, s, "POST", "/api/approvals/"+out["id"]+"/approve", "OWNER", ""); c != 200 {
		t.Fatalf("owner approve failed: %d", c)
	}
	if !strings.Contains(led.String(), "rejected_not_owner") || !strings.Contains(led.String(), `"by":"owner"`) {
		t.Fatalf("decisions not ledgered: %s", led)
	}
}

func TestDisallowedActionDenied(t *testing.T) {
	s, _ := setup(t)
	if c := do(t, s, "POST", "/api/approvals", "AGENT", `{"Action":"email.send"}`); c != 403 {
		t.Fatalf("send should be denied by policy, got %d", c)
	}
}

func TestKillAnyoneResumeOwnerOnly(t *testing.T) {
	s, _ := setup(t)
	do(t, s, "POST", "/api/kill", "AGENT", "")
	if c := do(t, s, "POST", "/v1/chat/completions", "AGENT", chatBody); c != 503 {
		t.Fatalf("want 503 got %d", c)
	}
	if c := do(t, s, "POST", "/api/resume", "AGENT", ""); c != 403 {
		t.Fatalf("agent resumed: %d", c)
	}
	if c := do(t, s, "POST", "/api/resume", "OWNER", ""); c != 200 {
		t.Fatalf("owner resume failed %d", c)
	}
}
