# BorgClaw v1 build spec (draft, November 2026)

Status: draft planning note. Written 29 November 2026. Code facts are from `akillies/borgclaw` commit `5522cb9` unless noted.
This is not permission to build, and it is not a tagged release. Building security fixes and v1 features is a separate job, as pull requests the maintainer merges.
Spend default: zero. No network or router changes are proposed as a done deal.

Related: [lan-routing-survey-2026-11.md](lan-routing-survey-2026-11.md), [scout-loop.md](scout-loop.md), [prototypes/gate](../../prototypes/gate/).

---

## 0. Summary

- **This is finishing BorgClaw, not inventing a new system.** Most of the scaffolding is already in the repo: mDNS discovery, USB profiles, hardware detection and model choice, the contribution dial, an approval queue, a halt switch, a NATS bus, a LiteLLM router that rebuilds itself from drone heartbeats, a scheduler, a dashboard, an MCP server, a bash CLI and a model-leaderboard scanner (see the table in §A2, every row with a path). What is missing is what makes it safe and useful in 2026: real owner-versus-agent separation, enforced budgets, a cost ledger, encrypted pairing, and a front door any agent can use.
- **v1 release cut (§A1):** install on one always-on machine; point an existing agent (Hermes, OpenClaw, or anything OpenAI-compatible) at it by changing one URL; pair a second machine with a code; see approvals and the ledger in the dashboard and CLI; run the 30-minute email and calendar routine against a fake mailbox first.
- **Three ways in (§A3):** casual ChatGPT or Claude Desktop users hand small jobs to the house through MCP; claw and Hermes users change one setting; power users let BorgClaw place models by machine and balance the house while their central agent still talks to one address.
- **Critical finding (VERIFIED, `mcp-server/index.js:136-165`, `services/queen/server.js:328-345`):** the shipped MCP server gives any connected AI client `borgclaw_approve`, `borgclaw_reject` and `borgclaw_halt`, and the Queen API uses one shared hive secret for drones, MCP clients and the owner alike. So today an agent can approve its own request. v1 removes approve and reject from MCP and splits owner and agent credentials. The prototype in `prototypes/gate` proves the split in tests (§A7).
- **Distributed compute verdict:** route whole jobs to machines that already hold the model; split a model across machines only when it fits nowhere, wired only. No surveyed project combines owner approval, budgets, a ledger and old-hardware drones; agentgateway, Mesh LLM, LocalAI and PAIR are the candidates to sit behind the Gate (§A6 and the [routing survey](lan-routing-survey-2026-11.md)).
- **Drone holes from earlier review still stand (§6.3):** the drone listens on all interfaces over plain HTTP, `/chat` and four other paths skip auth, the RPC worker is open, and the Queen prints its secret on first start. Phase 1 fixes these first.

---

## A1. v1 release cut: what "significant and usable" means

A release an owner can install and use daily. Suggested tag: `v0.3.0` (INFERRED number) with release notes. Scope:

| # | In v1 | Acceptance (must pass on the owner's machines) |
|---|---|---|
| 1 | Security fixes from §6.3 plus the two new rows (MCP approve tools, shared credential) | Each §6.3 test passes; no endpoint answers without a credential |
| 2 | **Gate front door** on the Queen: OpenAI-compatible `/v1/chat/completions`, `/v1/models`, `/v1/embeddings` with per-agent tokens | Hermes (`model.base_url`) and OpenClaw (`models.providers.*.baseUrl`, `api: openai-completions`) work by changing one setting (sources §A3.2) |
| 3 | **Budget caps enforced** per agent (tokens per day; dollars per day for cloud backends) | Agent over cap gets HTTP 429 and an approval request, not a silent overrun |
| 4 | **Cost ledger**: one JSONL line per call (agent, backend, model, tokens in/out, est. cost, latency, outcome), hash-chained | `borgclaw ledger verify` passes; totals match the dashboard |
| 5 | **Owner-only approvals** with out-of-band confirmation (dashboard passkey session or phone tap via ntfy action) | An agent token cannot approve, reject, resume, revoke or change budgets (tests in §A7 and §11) |
| 6 | **Network pairing**: drone appears by mDNS, owner enters a 6-digit code, mutual TLS after | Second machine paired in under 2 minutes without a terminal; revoked within 60 seconds |
| 7 | **Placement routing** over paired drones (whole requests) | Request goes to an awake machine that already has the model; failover when a drone drops |
| 8 | **CLI v1** (§A4) | Every command in §A4 marked v1 works on macOS, Windows and Linux |
| 9 | **MCP v1** for Claude Desktop and Claude Code (stdio), handoff tools only (§A3.1) | Claude Desktop calls `local_summarize` and the call appears in the ledger |
| 10 | **Routine #1**: email and calendar every 30 minutes, never-send in code, fixture mailbox first | 7 days on the fixture with zero sends, then read-only on a real inbox if the owner opts in |
| 11 | **CI**: drone build matrix (7 targets), `go test`, Queen tests, gitleaks, OSV scan, image digest check | Green on the release tag |

Not in v1 (v1.1 or later, §12): signed USB stick join, Wake-on-LAN, scout PRs with local benchmarks, automatic security patch PRs, ChatGPT reach (needs a public URL or OpenAI's tunnel, owner's call), PAIR, LM Studio, Mesh LLM or LocalAI backend adapters, agentgateway as data plane, an optional compute VLAN guide, an Android drone, a Go port of the Gate, a separate front-end layer.

---

## A2. Scaffolding already in the repo, and what is new

Status words: **IN CODE** (path; VERIFIED by reading or grepping the repo at `5522cb9`), **PARTIAL** (some code exists; the gap is named), **README ONLY** (claimed in docs, no code found), **NEW** (not in repo or docs). "Works" is not claimed for anything not run; only the Go drone was cross-compiled (7 targets) and nothing was run end to end.

| Capability | Status | Where it lives today | What v1 or later adds |
|---|---|---|---|
| mDNS discovery | IN CODE | `node/mdns.go` (drone); Queen references in `services/queen/server.js` | Discovery stays; trust moves to pairing code plus mTLS (v1) |
| USB drone profiles | IN CODE | `scripts/prepare-usb.sh` (scout, worker, scholar, arsenal); `POST /api/hive/make-disk` in `server.js:672` | Signed stick, no auto-run, explicit owner approval (v1.1) |
| Bootstrap and installers | IN CODE | `scripts/bootstrap.sh`, `scripts/bootstrap.ps1` | Non-root service install, uninstall (v1) |
| Hardware detection | IN CODE | `node/metrics.go` (`MetricsCollector`) | Report a capability tier at pairing (v1) |
| Model selection by hardware | IN CODE | `node/modelselect.go` | Placement uses it plus the index scores (v1, v1.1) |
| Contribution dial (throttle) | IN CODE | `node/throttle.go` | Owner-set per device; never raised by an agent (v1) |
| Drone heartbeat and node registry | IN CODE | `node/main.go`, `services/queen/server.js` (`borgclaw nodes`) | Signed by device certificate (v1) |
| Whole-request routing / load balance | PARTIAL | `services/queen/server.js:138-204` rewrites `config/litellm.yaml` from heartbeats and LiteLLM balances | Native placement in the Gate; LiteLLM becomes optional (v1) |
| Prompt cache | PARTIAL | `config/litellm.yaml` cache settings | Moves with LiteLLM to optional; Gate-level cache later (INFERRED) |
| NATS bus | IN CODE | `services/queen/lib/nats.js` | Bind to the Gate node only; credentials (v1) |
| llama.cpp RPC worker (model split) | IN CODE (insecure) | `node/rpc_worker.go`, binds `0.0.0.0`, no auth | Off by default, isolated VLAN only, opt-in (v1) |
| Approval queue | PARTIAL | `services/queen/lib/approvals.js` (persisted to `data/approvals.json`), `/api/approvals*` `server.js:917-970` | Owner-only decisions; today any holder of the hive secret, including MCP clients, can approve (v1) |
| Kill switch (halt / resume) | PARTIAL | `POST /api/hive/halt`, `/api/hive/resume` `server.js:610`, `655`; `borgclaw halt`/`resume`; MCP `borgclaw_halt` | Anyone may halt; only the owner may resume (v1) |
| Budget caps | README ONLY (config fields) | Fields in `agents/*/agent.json`; no enforcement found in `services/queen` (grep `budget`: no hits) | Enforced per agent at the Gate (v1) |
| Per-task cost ledger | README ONLY | Activity log exists (`services/queen/lib/activity.js`) but records no cost | Hash-chained JSONL ledger (v1) |
| Scheduler (cron loops) | IN CODE | `services/queen/server.js` (`scheduledTasks`, `cronMatches`), `config/scheduled/*.yaml` (7 tasks) | Scripts allowlist and never-send in code (v1, §A5) |
| Workflows | IN CODE | `services/queen/lib/workflow.js`, `/api/workflows*` | Every outbound step through approvals (v1) |
| Sandbox for tasks | PARTIAL | `services/queen/lib/sandbox.js` | Non-root, egress allowlist checks (v1) |
| Dashboard | IN CODE | `services/queen/views/dashboard.js`, cookie session gate `server.js:328-336` | Ledger, budgets, devices and approvals views; passkey owner session (v1) |
| MCP server | IN CODE (unsafe tools) | `mcp-server/index.js`, stdio, 10 tools including approve, reject, halt, `read_file`, `fetch_url` | Handoff tools only; approve and reject removed; per-agent token (v1) |
| CLI | PARTIAL | `borgclaw` bash script: start, stop, connect, halt, resume, deploy (SSH), secret, status, dashboard, nodes, logs, bootstrap | Cross-platform CLI with approvals, ledger, devices, budgets; SSH deploy retired (v1, §A4) |
| Self-Improve (scout and model index) | PARTIAL | `services/queen/lib/leaderboard.js` (Ollama library scan against `config/models.json`, `/api/models/available`), `config/scheduled/self-improvement-scan.yaml` and `autoresearch.yaml`. Whether these ever ran: UNKNOWN | Local benchmarks on fixture jobs, PR with before/after numbers, entry gate R0 (v1.1) |
| Security self-maintenance loop | NEW | None (no advisory watch, no secret scan in CI) | Daily OSV, digest and gitleaks checks; patch PRs (v1 CI, v1.1 PRs) |
| Entry gate for components (R0) | NEW | None | Pinned versions plus hashes, provenance, licence, CVE, no root (v1 for images; v1.1 for models) |
| Owner vs agent credentials | NEW | One shared hive secret for everything (`server.js:328-345`) | Per-agent tokens; owner via passkey or device certificate (v1) |
| Pairing code plus mutual TLS | NEW | Plain HTTP with a bearer secret | v1 |
| OpenAI-compatible Gate front door | NEW | Queen has `lib/chat.js` for its own chat; no `/v1/*` proxy for outside agents | v1 |
| House awareness API | PARTIAL | Heartbeats, `lib/health.js`, `borgclaw status` | One `/api/house` snapshot with freshness (v1, §A5.1) |
| Wake-on-LAN | NEW | None found | v1.1 |
| NVIDIA PAIR backend | NEW | None | Optional adapter (v1.1) |
| Agent registry | PARTIAL | `agents/*/agent.json` configs; self-registration claimed in README, not found | Agents registered by the owner with a token and budget (v1) |

Reading of the table (INFERRED): of 30 rows, 12 are in code, 9 partial, 2 README only, 7 new. v1 is mostly closing the partial rows and the governance gaps.

Corrections to earlier internal notes (keep these, they were wrong once): Self-Improve is PARTIAL, not absent. A bash CLI already exists; v1 extends it rather than adding one. PAIR supports Macs from M1 (nvidia.com), plus Windows 11 and Linux on x64 and arm64; NVIDIA's own pages disagree on Intel Macs (see the routing survey).

---

## A3. Who it is for: three ways in

### A3.1 Casual: ChatGPT or Claude Desktop hands small jobs to the house

Three speeds (INFERRED design): the frontier chat keeps hard thinking; small jobs (extract, classify, tag, short summary, embed, rewrite) go to a house model through MCP; anything that is only a rule, check or schedule runs as an approved script with no model (§A5).

MCP tools v1 exposes (all marked `readOnlyHint` where they change nothing):
`local_summarize`, `local_extract` (JSON schema in, JSON out), `local_classify`, `local_tag`, `local_embed`, `house_status`, `ledger_summary`, `request_approval` (queues only), `run_script` (allowlisted script ids only, §A5). No approve, reject, resume, file read or arbitrary fetch tool.

How each client connects:

| Client | How it reaches a house MCP server | Source | Plan |
|---|---|---|---|
| Claude Desktop (macOS, Windows) | Local stdio server via `claude_desktop_config.json` `mcpServers`, or a one-click `.mcpb` bundle; runs on the user's machine and can reach systems behind their firewall without cloud infrastructure | https://claude.com/docs/connectors/building/mcpb, https://support.claude.com/en/articles/10949351-getting-started-with-local-mcp-servers-on-claude-desktop | **v1**: ship `borgclaw.mcpb`, a thin stdio proxy that calls the Gate on the LAN with an agent token |
| Claude Code | Local stdio server (`claude mcp add`) | INFERRED | **v1**, same proxy |
| Claude remote connector | Server URL reached through Anthropic's infrastructure | https://claude.com/docs/connectors/building/mcpb | Not needed; skip |
| ChatGPT (web only) | Plugins page, "Add custom MCP server", Server URL or Secure MCP Tunnel; SSE or streaming HTTP; OAuth or no auth; Pro plans read and fetch tools only; Business/Enterprise full | https://developers.openai.com/api/docs/guides/custom-mcp-server, https://dev.to/kinzarra/chatgpt-mcp-how-to-add-an-mcp-server-now-that-developer-mode-is-gone-4ia | **v1.1, needs an explicit yes**: it means an inbound path from OpenAI into the house (tunnel or public URL plus OAuth). Default off |

Token saving is measured, not promised: the ledger records local tokens served to each frontier client so `borgclaw ledger --by client` shows what was kept off the frontier model. INFERRED that it saves money; UNKNOWN by how much until measured.

### A3.2 Harness users: one setting

| Harness | The one setting | Source |
|---|---|---|
| Hermes Agent | `model.provider: custom`, `model.base_url: http://<gate>:4000/v1`, `api_key: <agent token>`; also works as a fallback provider | https://hermes-agent.nousresearch.com/docs/integrations/providers, https://hermes-agent.nousresearch.com/docs/user-guide/features/fallback-providers |
| OpenClaw | `models.providers.borgclaw.baseUrl: http://<gate>:4000/v1`, `api: openai-completions`, `apiKey: <agent token>`; OpenClaw trusts exactly that origin | https://docs.openclaw.ai/gateway/config-tools/custom-providers, https://docs.openclaw.ai/gateway/local-models/ |
| T3 Code, others | Any client that takes an OpenAI-compatible base URL | INFERRED |

They keep their loop, skills and memory. They gain approvals before anything leaves the house, enforced budgets, a ledger, old machines as capacity and the weekly scout. If BorgClaw ever asks them to migrate, it is not additive (INFERRED).

### A3.3 Power users: run the house fleet

Same Gate, used harder. BorgClaw places models by tier (§2) and routes whole jobs to the drone that already holds the model; the central agent sees one address and one model list (`/v1/models` lists logical names such as `house-small`, `house-code`, `house-big`). Optional backends behind the Gate: PAIR for RTX and Mac machines, LM Studio LM Link, Mesh LLM or LocalAI meshes (v1.1, after R0). Splitting one model across machines stays opt-in and wired only.

---

## A4. CLI

One cross-platform CLI (Go, ships with the drone binary; INFERRED choice for single-binary installs). Two credential classes:

- **Agent-safe** (agent token or owner): `status`, `house`, `nodes`, `models`, `ledger [--by agent|client|backend] [--since]`, `ledger verify`, `approvals list`, `approvals request`, `halt`, `index show`, `scout report`.
- **Owner-only** (needs out-of-band confirmation on the owner's phone or a dashboard passkey session; the CLI can ask, never decide): `approvals approve|reject <id>`, `resume`, `devices pair|revoke <id>`, `budgets set`, `policy apply`, `usb make` (v1.1), `admit <component>` (v1.1), `scripts admit <file>`.

Why the confirmation step: an agent running as the same OS user can read any file the CLI could use as a credential, so a local token alone cannot prove the caller is the owner (INFERRED). Retired: `borgclaw deploy` over SSH (R2).

---

## A5. Intelligent, adaptive, aware, plug and play as tests, and deterministic automation

### A5.1 Testable definitions

| Word | Requirement | Test |
|---|---|---|
| Aware | `GET /api/house` returns every machine (online, tier, models loaded, load, temperature if available, contribution dial), queue depth, approvals waiting, today's cost; each field carries its age | Every field updated within 30 s of a change (heartbeat is 30 s today, INFERRED from `node/main.go`) |
| Intelligent | Placement score per request: model present, tier fit, current load, wake cost, owner's dial | With two drones, a request goes to the awake one holding the model, not the idle one that would need a pull |
| Adaptive | Join, leave, sleep or a model swap changes routing with no config edit | Unplug a drone mid-run: the next request fails over within 60 s |
| Plug and play | New machine to serving in under 2 minutes, no terminal, owner approves once | Timed pairing test on Windows, macOS and Linux |

### A5.2 Scripts and loops without a model

- Scripts live in `scripts.d/<id>/` with `manifest.yaml`: id, sha256, interpreter, declared inputs, allowed egress hosts, allowed paths, timeout, schedule. Admitted by the owner (`borgclaw scripts admit`); any edit changes the hash and needs re-admission.
- Run by the existing scheduler (`config/scheduled`, `server.js` `cronMatches`) inside the sandbox as a non-root user, never with a shell string built from model output.
- Starter loops (generic examples): house health heartbeat (hourly), image digest and OSV check (daily), GPU box sleep policy (every 5 minutes, v1.1 with WoL), backup of the Gate's `data/` to a second machine with copy-only semantics (nightly), email and calendar check (30 minutes; uses a small model only to classify).

---

## A6. Compute and protocol choices

Full evidence: [lan-routing-survey-2026-11.md](lan-routing-survey-2026-11.md).

| Layer | v1 choice | Behind the Gate later | Dropped for homes |
|---|---|---|---|
| Front door | OpenAI-compatible HTTP plus MCP (stdio proxy) | agentgateway as the data plane (evaluate v1.1) | Envoy AI Gateway, kgateway, AIBrix (Kubernetes) |
| Engines on drones | Ollama (localhost only), llama.cpp `llama-server` | vLLM or SGLang on a strong Linux GPU box; LocalAI | TensorRT-LLM, TGI |
| Cross-machine routing | Gate placement over paired drones | PAIR, LM Link, Mesh LLM, LocalAI federation | OpenRouter except as one cloud backend |
| Model splitting | Off by default; llama.cpp RPC opt-in, wired, isolated VLAN | exo for Mac clusters; Mesh LLM stages | prima.cpp, Distributed Llama (root in docs), Petals, MLX launcher (needs SSH) |
| Transport | mDNS for discovery, mTLS for trust, NATS internal | QUIC (with Mesh LLM) | libp2p, gRPC for v1 |
| Off-LAN | Router WireGuard or the Tailscale app on phones | | Tailscale container with `NET_ADMIN` and host networking |

---

## A7. Gate prototype (VERIFIED, `prototypes/gate`, tests re-run 30 November 2026)

A short Go prototype of the front door: OpenAI-compatible chat proxy, per-agent tokens and budgets, hash-chained ledger, approval queue, kill and resume. `go test` passes 6 tests: chat is ledgered; unknown agent rejected; budget pauses the agent; **an agent cannot approve its own request; only the owner can**; a disallowed action is denied; anyone can halt, only the owner resumes. It is a design check, not the implementation; production adds the out-of-band owner confirmation and mTLS.

---

## 1. Hard rules (enforced in code, not prose)

| ID | Rule | Enforced by |
|---|---|---|
| R0 | **Entry gate:** no component, image, binary or model is admitted unless it passes §6.1. Fail = excluded regardless of speed or cost. | `borgclaw admit` check in CI and at install; index status must be `admitted` before the Gate will route to it |
| R1 | **Never root.** Gate, drones, routers and model servers refuse to start as uid 0 / Administrator / SYSTEM. Containers run with a non-root user, `cap_drop: [ALL]`, read-only root filesystem and no host network. | Startup self-check; CI test; container policy lint |
| R2 | **No shell job type, ever.** Drones accept only allowlisted job types (§4.2). There is no "run this command" path in the protocol. | Protocol schema; drone rejects unknown types; test |
| R3 | **Draft Then Approve.** Anything that leaves the house (email, calendar change, post, purchase, PR merge) waits in the approval queue. Routines can create drafts, never send. | Gate approval queue (exists, VERIFIED in `services/queen/lib/approvals.js`) plus adapters that have no send method (§9) |
| R4 | **Never Delete.** Destructive file operations go to a trash folder with a retention date; no hard deletes by agents. | Gate file adapter; sandbox (exists, VERIFIED `services/queen/lib/sandbox.js`) |
| R5 | **Budget caps auto-pause.** Per-agent and per-routine spend and token caps; cloud calls stop when hit. | Gate proxy (README claim only today) |
| R6 | **Kill switch.** One command or one phone tap halts all jobs and revokes in-flight leases. | Exists for workflows (VERIFIED `POST /api/hive/halt`); extend to drones |
| R7 | **Private context stays private.** Credentials and personal data live only in the Gate's private data directory; never in the repo, never in logs shipped anywhere. | Repo secret scan (gitleaks); log redaction test |
| R8 | **Pinned and fingerprinted.** Every dependency, image and model is pinned by version plus hash or digest. Floating tags fail CI. | Lint in CI. Four images were pinned in the privacy-sweep branch (`5522cb9`) |

Honest limit: no check can guarantee "never" for other people's software. These rules make every part vetted, fenced and watched, so a problem is caught and pulled fast. INFERRED.

---

## 2. Capability tiers

The owner's machine inventory (age, OS, RAM, GPU, wired or WiFi) is UNKNOWN until they list it. Tiers below are a mapping, not a census.

| Tier | Typical hardware | Role | Model size it can serve | How it runs |
|---|---|---|---|---|
| **T0 Thin client** | Phones, tablets, very old machines | Dashboard, approvals, push alerts; no inference | none | Web app over LAN or home VPN; push via self-hosted ntfy |
| **T1 CPU drone** | Old laptops and desktops, Intel Macs, any CPU-only box with 8 GB RAM or more | Small jobs: extraction, tagging, classification, short summaries; optional browser worker later | 1B to 4B at Q4 (VERIFIED fit, fitlocally.com; CPU speed UNKNOWN until measured) | Go drone + Ollama or llama.cpp native |
| **T2 Accelerated drone** | Apple Silicon Macs; PCs with 6 to 12 GB NVIDIA GPUs (RTX 3070 class) | Drafting, 9B generalist, small MoE, local router model | 4B to 9B dense, 8B-A1B MoE (VERIFIED fit for 8 GB, fitlocally.com) | Go drone + Ollama (MLX on Apple Silicon, CUDA on NVIDIA); NVIDIA PAIR if RTX 20+ or Apple Silicon (M1+ per nvidia.com; the playbook also lists Intel Macs) |
| **T3 Heavy drone** | 16 GB+ GPU or 32 GB+ unified memory | Larger MoE or 20B to 30B class | depends on memory | As T2; GPU box sleeps until woken |
| **Gate node** | The always-on, lowest-wattage machine that has at least 8 GB RAM and wired Ethernet | Runs the Gate (Queen v2), approval queue, ledger, scout, security loop, routine scheduler; can also be a T1/T2 drone | small model for routines | Container where Docker or Podman exists; native service otherwise |

The drone auto-classifies on first start (CPU, RAM, GPU, OS) and reports a tier; the owner confirms it during pairing. The drone already detects hardware and picks models (VERIFIED `node/modelselect.go`, `node/metrics.go`). INFERRED for the tier mapping.

---

## 3. What runs where

### 3.1 Components

| Component | Runs on | Packaging (preferred, then fallback) | Status today |
|---|---|---|---|
| **Gate** (Queen v2: policy, approvals, budgets, ledger, scheduler, dashboard, OpenAI-compatible proxy) | Gate node | Container (rootless Podman or Docker, non-root) then native Node.js service under a dedicated low-privilege user. Long term: port the core to Go so it is also a single static binary (INFERRED recommendation) | Queen exists in Node.js with approval queue, kill switch, scheduler, dashboard (VERIFIED `services/queen/server.js`) |
| **Drone** | Every T1 to T3 machine | Single static Go binary, `CGO_ENABLED=0`, `-trimpath` (no build paths embedded) | Exists (VERIFIED `node/`) |
| **Model server** | Each drone | Ollama native (macOS, Windows, Linux) or llama.cpp `llama-server` | External; pinned per R8 |
| **PAIR** (optional backend) | RTX 20+ and Mac drones (M1+; Intel Macs per playbook) | As shipped by NVIDIA, behind the Gate | External, v1.0.0 13 Oct 2026 (VERIFIED routing survey §1); Windows 11, Linux and macOS on x64 and arm64; CPU-only serving nodes UNKNOWN |
| **Event bus** | Gate node | NATS container, pinned (`nats:2.10-alpine`, VERIFIED `docker-compose.yml`); digest pin still to add | Exists |
| **Push alerts** | Gate node | ntfy container, pinned at `5522cb9` | Exists |
| **Metrics** | Gate node, optional | Prometheus and Grafana, pinned at `5522cb9`; default Grafana password must be forced to change on first run | Exists; default `borgclaw` password (VERIFIED `docker-compose.yml`) |
| **Remote access** | Owner devices | Home router VPN (WireGuard) if the router supports it, else Tailscale native app. Not the Tailscale container with `NET_ADMIN, SYS_MODULE` and host network (VERIFIED `docker-compose.yml`), which breaks R1 | Owner's choice |
| **LiteLLM** | none, by default | Removed from the default path; the Gate's own thin proxy does OpenAI-compatible routing. LiteLLM stays optional only if it passes R0 at a pinned digest | Pinned to `main-v1.63.14.dev1` today (VERIFIED `docker-compose.yml`); two 2026 supply-chain compromises (VERIFIED https://docs.litellm.ai/blog/security-update-march-2026, https://docs.litellm.ai/blog/security-incident-oct-21-2026) |

### 3.2 Request path

`Agent (Hermes, a claw, a routine, or any OpenAI-compatible client) → Gate proxy :4000 (policy check → budget check → approval if outbound → ledger write) → backend chosen by router (drone over mTLS | PAIR endpoint | cloud provider) → response → ledger close.`

Nothing reaches a drone or the cloud without passing the Gate. INFERRED design.

### 3.3 Cross-platform evidence

- Drone cross-compiled from `5522cb9` with `CGO_ENABLED=0 -trimpath`: linux/amd64, linux/arm64, linux/arm (32-bit), darwin/arm64, darwin/amd64, windows/amd64, windows/arm64 all built, 11 to 13 MB each. VERIFIED (build on 28 November 2026, Go 1.27.3). Android/arm64 not tested (the run was interrupted). UNKNOWN.
- The drone has no `_test.go` files today and no CI. VERIFIED (`node/` listing).
- The repo's own build script builds linux/amd64 only (VERIFIED `scripts/prepare-usb.sh`; `borgclaw` wrapper) and has a `TODO: detect intel vs arm` for Macs (VERIFIED in the `borgclaw` script).
- Phones: iOS cannot run a background worker, so it is T0 only. Android as a light drone is possible in principle (Go builds for android) but battery, thermal and background limits make it a later experiment. INFERRED.

---

## 4. Interfaces

### 4.1 Gate API (HTTPS on the Gate node; owner devices and agents)

| Endpoint | Purpose |
|---|---|
| `POST /v1/chat/completions`, `POST /v1/embeddings` | OpenAI-compatible proxy; header `X-BorgClaw-Agent` names the caller for budget and ledger |
| `POST /api/jobs` / `GET /api/jobs/{id}` | Submit and poll typed jobs (§4.2) |
| `GET /api/approvals`, `POST /api/approvals/{id}/approve\|reject` | Approval queue (exists in some form, VERIFIED) |
| `POST /api/kill`, `POST /api/resume` | Kill switch |
| `GET /api/ledger?since=` | Cost and action ledger, JSONL |
| `GET/POST /api/devices`, `POST /api/devices/{id}/revoke` | Paired devices, revocation |
| `GET /api/index` | Component and model index (§7) |

Auth: owner devices with a paired client certificate or a passkey session; agents with a per-agent token scoped to allowed job types and a budget. INFERRED.

### 4.2 Drone protocol (Gate to drone, mutual TLS only)

- Transport: HTTPS with mutual TLS; drone presents a device certificate signed by the house CA; Gate presents its server certificate; both sides pin the house CA. Plain HTTP removed. INFERRED design; replaces the shared bearer secret (VERIFIED `node/server.go`).
- Drone listens only on the interface the owner picked at pairing (default: the LAN or a dedicated compute VLAN address), never `0.0.0.0`. Health endpoint behind mTLS too.
- Job envelope: `{job_id, type, model_id, model_digest, input, limits{max_tokens, timeout_s}, lease_expires}`; signed lease from the Gate.
- **Allowed job types:** `infer`, `embed`, `classify`, `health`, `model.pull` (only digests listed as admitted in the index), `rpc.shard` (off by default; LAN or isolated VLAN only), `browser` (off by default; separate opt-in per device). Anything else returns 400 and is logged. No shell, file write or exec type. (R2)
- Contribution dial: `PUT /contribution` stays (exists, VERIFIED `node/server.go`) but only from the Gate's certificate.
- Revocation: Gate keeps a revocation list; drones refresh it each heartbeat (exists: 30-second heartbeat, VERIFIED README); certificates are short-lived (30 days, auto-renewed) so a lost device dies on its own. INFERRED.

### 4.3 Files (plain, diffable)

- `config/policy.yaml`: never-delete paths, approval-required actions, sandbox roots, egress allowlist, budget defaults, allowed job types per agent.
- `index/components.yaml` and `index/models.yaml`: the living index (§7).
- `data/ledger/YYYY-MM.jsonl`: one line per call or action: time, agent, routine, job type, backend, model and digest, tokens, cost (0 for local), approval id, result, `prev_hash` (cheap tamper evidence).
- `data/private/`: optional local knowledge packs, OAuth tokens, house CA key. File mode 0600 or OS keychain. Never in git (R7).

---

## 5. Onboarding

### 5.1 Thumb drive (builds on the existing USB profiles, VERIFIED `scripts/prepare-usb.sh`)

1. On the Gate, the owner runs `borgclaw usb make /path/to/stick --profile worker`. It writes:
   - drone binaries for all 7 targets, plus `manifest.json` with SHA-256 of every file, **signed** with the house release key (ed25519);
   - the house CA fingerprint;
   - a **one-time join token** (128-bit, single use, expires in 24 hours, bound to that stick);
   - per-OS launchers: `Join BorgClaw.command` (macOS), `Join BorgClaw.cmd` (Windows), `join.sh` (Linux);
   - cached models for the profile (existing behaviour), each listed by digest.
2. On the new machine the owner opens the launcher by hand. **Nothing auto-runs.** INFERRED: current macOS and Windows do not auto-run from USB; we rely on that and ship no autorun file.
3. The launcher checks the manifest signature and every hash **before** running anything; any mismatch stops with a clear message.
4. It installs the drone as a user-level service (macOS LaunchAgent; Windows per-user scheduled task or a service under a dedicated low-privilege account; Linux dedicated `borgclaw` system user with systemd hardening: `NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome`, `PrivateTmp`). Never root (R1).
5. It shows the device's fingerprint as four words; the Gate dashboard (or phone) shows the same four words and a **Join?** card. The owner taps approve. Only then is the device certificate issued.
6. Known friction: unsigned binaries trigger macOS Gatekeeper and Windows SmartScreen warnings. Removing them needs Apple Developer ID notarization and Windows code signing (both paid, optional). Without them the owner right-clicks Open once. INFERRED.

USB stick join is v1.1; v1 uses network pairing (§5.2).

### 5.2 Home network (zero-config)

1. Owner installs the drone (download from the Gate's dashboard on the LAN, or from the stick) and starts it.
2. The drone finds the Gate by mDNS (`_borgclaw._tcp`, exists, VERIFIED `node/mdns.go`). It also accepts a typed Gate address if mDNS is blocked across VLANs.
3. The drone shows a **6-digit pairing code and a QR**; the owner enters or scans it on the Gate dashboard or phone within 10 minutes. The code is single use.
4. Both sides confirm the four-word fingerprint; owner approves; the Gate signs the device certificate; from then on only mutual TLS.
5. mDNS only discovers; it never grants trust. A spoofed Gate fails because the drone pins the house CA shown in the QR or on the stick. INFERRED.

### 5.3 Should SSH be used?

**No, not as BorgClaw's control channel.** SSH gives a full shell, which breaks R2. Today `borgclaw deploy` copies the drone over SSH and SCP (VERIFIED in the `borgclaw` wrapper). Plan:

- Replace `borgclaw deploy` with the two onboarding paths above.
- SSH stays only as the owner's manual admin tool: key-only (password login off), LAN or VPN only, never exposed to the internet, never used by agents or the Gate.

---

## 6. Security

### 6.1 Entry gate (R0). Every check must pass

| # | Check | How | Fail means |
|---|---|---|---|
| 1 | Pinned version plus hash or digest | Lockfiles (`package-lock.json`, `go.sum`), image `@sha256:`, model file SHA-256 | Excluded |
| 2 | Provenance | Official org or repo; signed release or build attestation where offered; maintained (release in the last 12 months) | Excluded |
| 3 | Licence | OSI licence for code; open-weights licence that allows the intended use for models (record it) | Excluded |
| 4 | Known vulnerabilities | OSV database and image scanning; no unfixed High or Critical | Excluded until fixed |
| 5 | Runs without root | Non-root user, no `privileged`, no host network, `cap_drop: [ALL]`, read-only root filesystem | Excluded (or a written exception only the owner can grant) |
| 6 | Least privilege | Declared network egress (allowlist), file paths and ports only | Excluded |
| 7 | No hidden remote access | No bundled remote-admin agents, kernel drivers or "phone home" that cannot be turned off; telemetry off by default | Excluded |
| 8 | Safe model formats | GGUF or safetensors only; no pickle-based checkpoints | Excluded |
| 9 | Recorded | Entry written to the index with the check results and date | Not routable |

Already known to fail #5 today: the Tailscale service (`NET_ADMIN`, `SYS_MODULE`, host network; VERIFIED `docker-compose.yml`). Under review for #2/#4: LiteLLM (two 2026 compromises, URLs in §3.1).

### 6.2 Self-maintenance security loop. Runs daily and on every PR, outside the weekly scout

1. Secret scan of the repo and the Gate's config: gitleaks.
2. Dependency advisories: OSV for npm and Go lockfiles; image scanning for every pinned image; GitHub security advisories for each component in the index.
3. Drift check: anything not pinned, or a digest that changed upstream, fails.
4. **On a hit with a fix:** open a security patch PR at once (title `security:`), with the advisory link, the new pin and test results. Owner merges.
5. **On a hit without a fix:** quarantine. Set the component to `blocked` in the index, the Gate stops routing to it, and a push alert goes to the owner.
6. The scanners themselves are pinned and pass R0.

### 6.3 Code gaps to fix first (VERIFIED in `node/server.go`, `node/config.go`, `node/rpc_worker.go`, `services/queen/server.js`, `mcp-server/index.js`)

| Gap | Fix | Test |
|---|---|---|
| Drone listens on `:9091` on all interfaces | Bind to the paired interface | Port not reachable from another subnet |
| `/`, `/health`, `/chat`, `/metrics/prom`, `/screensaver` skip auth even with a secret set; with no secret every endpoint is open | Mutual TLS on everything; refuse to start without a device certificate | Request without a client certificate fails |
| Plain HTTP with a shared bearer secret | Mutual TLS with per-device certificates | Wrong-CA certificate rejected |
| llama.cpp RPC worker binds `0.0.0.0` without auth (upstream calls RPC "fragile and insecure") | Off by default; bind to an isolated VLAN only; owner opt-in per device | Off unless enabled |
| Queen prints the full hive secret to the console on first run | Print only the first characters; show the full value once in the dashboard | Log scan |
| Default Grafana password | Force a change on first run | Login with the default fails |
| Queen executes action tags written by its own model reply | Route every action through the approval queue | Injected tag does nothing without approval |
| MCP server exposes `borgclaw_approve`, `borgclaw_reject` and `borgclaw_halt` to any connected AI client | Remove approve and reject; keep halt; handoff tools only (§A3.1) | MCP tool list has no decision tools; approve via MCP impossible |
| One shared hive secret authenticates drones, MCP clients and the owner | Per-agent tokens, device certificates, owner passkey or confirmation | Agent token gets 403 on every owner-only route |
| MCP `borgclaw_read_file` and `borgclaw_fetch_url` give clients file and network reach through the Queen | Drop from v1; any later file or fetch tool goes through R0 and an allowlist | Tools absent |
| Tailscale container runs with `NET_ADMIN`, `SYS_MODULE` and host networking | Remove from the default compose; use the router VPN or the native app | `docker compose config` shows no added capabilities |

These security fixes are a separate implementation job. This pull request does not change that code.

---

## 7. Self-Improve made real

Today: weekly scout workflows exist as YAML (VERIFIED `config/scheduled/autoresearch.yaml`, `config/workflows/autoresearch.yaml`, `config/scheduled/self-improvement-scan.yaml`: scan models, tools and devices, propose the top 3 for approval). Not found: a local test harness, before/after numbers or a PR step. Whether the workflow has ever run end to end: UNKNOWN.

The find-and-acquire loop itself is in [scout-loop.md](scout-loop.md).

### 7.1 Living index (`index/models.yaml`, `index/components.yaml`)

One entry per model or component: `id, kind, version, source_url, licence, digest, size_gb, min_tier, runtimes, entry_gate{result, date, notes}, scores{<job_id>: {quality, tok_s, p95_latency_s, peak_ram_gb, measured_on_tier, date}}, status (candidate | admitted | active | retired | blocked)`.

### 7.2 Weekly scout (Gate node, when the house is idle)

1. **Collect:** Hugging Face model listings for tracked orgs and size filters; GitHub releases for tracked repos (Ollama, llama.cpp, PAIR, NATS, ntfy and others); Ollama library; public benchmark boards as hints only. Read-only HTTP, egress allowlisted.
2. **Filter:** fits a tier the house has; licence acceptable; passes R0 checks 1 to 8 automatically where possible.
3. **Test locally:** pull the candidate (by digest) to one matching drone and run a **fixed local eval set** per job. The eval set never leaves `data/private/` and is never committed.
4. **Decide:** promote only if quality is higher than the incumbent's and latency and RAM stay within limits (defaults: quality +3 points or more, p95 latency no worse than +20%, fits the tier with 20% memory headroom; INFERRED, tunable).
5. **Propose:** open a PR that changes `index/*.yaml` and the routing config, with a before/after table. Draft Then Approve: owner merges.
6. **Roll back:** the previous entry stays `admitted`; `borgclaw index revert <id>` or a git revert restores it.

### 7.3 Acceptance

A seeded fake "better" model in a fixture registry produces a PR with correct numbers; a seeded model with a licence failure or a pickle file is excluded and logged.

---

## 8. House compute and network

- **One model per machine, router in front.** The Gate routes whole requests to the best free drone; PAIR can handle RTX 20+ and Mac machines; Go drones cover everything else. Splitting one model across machines (llama.cpp RPC) is for capacity only, wired and off by default. VERIFIED basis: routing survey.
- **Always-on node:** the Gate node only. **GPU box sleeps.** The Gate sends Wake-on-LAN when a job needs T2/T3 and nothing awake can take it; the drone tells the Gate when it is idle, and the box sleeps after 20 idle minutes. Models unload after 5 idle minutes (Ollama default). WoL is v1.1.
- **Optional compute VLAN:** fence drones and the Gate off from other household devices and from the open internet, except an egress allowlist through the Gate; use the VLAN for WoL and, if the router supports it, WireGuard for phone access. Caveat: Wake-on-LAN magic packets usually do not cross VLANs, so the Gate and the GPU box must share that VLAN, or the router must relay WoL. INFERRED. Whether a given router can do this is UNKNOWN until the owner checks.
- **Suggested firewall rules:** owner devices to Gate 443 allowed; Gate to drones on drone ports allowed; drones to the internet blocked except model downloads via the Gate; other household devices to the compute VLAN blocked. INFERRED.
- Power cost on a real house is UNKNOWN until measured on the owner's machines.

---

## 9. Routines on old hardware

Routine #1 first, alone, for a week. Later routines are owner-chosen (examples: a morning brief, meeting prep, inbox to tasks, a signal digest, a house health check).

**Routine #1: email and calendar check every 30 minutes (hours the owner sets)**

- Runs on: the Gate node (T1 is enough). Model: 2B to 4B on CPU, or a small local model on a T2 drone if one is awake (INFERRED).
- Access, only if the owner opts in and signs in themselves: mail read plus drafts; calendar read; calendar changes only as proposals in the approval queue. Writing approved events uses the narrowest scope available (UNKNOWN which Google scope is narrowest for this use).
- **Never-send, enforced in four layers:** (1) the mail adapter has no send method (only list, read, createDraft); (2) the egress allowlist blocks the send endpoints (`messages.send`, `drafts.send`) at the Gate proxy; (3) a test asserts zero send calls across 1,000 mocked runs; (4) every draft is logged in the ledger. Needed because Gmail's draft scope (`gmail.compose`) also permits sending (INFERRED, not re-checked this cycle).
- Skip-when-unchanged: hash the inbox and calendar state; no model call when nothing changed.
- Labels or folders the owner marks private are excluded by policy.

---

## 10. Test gates and acceptance per component

| Component | Test gate (must pass in CI before merge) | Acceptance on hardware |
|---|---|---|
| Repo baseline | gitleaks, OSV, floating-tag lint, Go build matrix for 7 targets (8 with android/arm64), Node tests | CI green on every PR |
| Drone | `go test` (new): refuses to run as root; rejects unknown job types; rejects a missing or wrong client certificate; binds only the configured interface; lease expiry honoured | Pairs, serves `infer` from Ollama, survives Gate restart, revoked within 60 s |
| Pairing | Expired, reused or wrong code rejected; fingerprint mismatch rejected; mDNS spoof (wrong CA) rejected | Owner pairs a drone in under 2 minutes with no terminal |
| USB | Tampered binary or manifest refused before execution; token single use and expires | Fresh machine joins from the stick with one approval |
| Gate policy, budget, approvals | Deny-by-default policy tests; budget cap pauses the agent; outbound actions always queue; kill switch stops in-flight jobs | Kill switch from the phone stops everything within 5 s |
| Proxy | OpenAI-compatible contract tests; every call writes exactly one ledger line; ledger hash chain verifies | Hermes or a claw points at the Gate and works unchanged |
| Security loop | Seeded vulnerable fixture opens a patch PR; unfixable fixture quarantines the component | First real advisory handled end to end |
| Scout | Seeded better model yields a PR with correct numbers; bad licence or pickle excluded | First real proposal reviewed by the owner |
| Routine #1 | Zero send calls across 1,000 mocked runs; send endpoints blocked at the egress proxy; skip-when-unchanged works | 7 days on a fixture, then optional live read-only: zero sends, drafts logged |
| Network | Optional VLAN rules tested from a household device (blocked) and an owner device (allowed); WoL wakes the GPU box from the Gate | GPU box sleeps and wakes on demand for a week |

---

## 11. Rollout with rollback

| Phase | What | Gate to start | Acceptance | Rollback |
|---|---|---|---|---|
| **P0 Clean** | Land the privacy-sweep branch (image pins, private-reference removal) | Maintainer merges that branch | gitleaks clean; no private names on main | `git revert` of the merge |
| **P1 Harden in code** | §6.3 gap fixes (including MCP and credential split); drone tests; CI (build matrix, gitleaks, OSV, lint); `policy.yaml` | P0 done; maintainer says go | CI green; all §10 drone and Gate tests pass | Revert PRs; nothing deployed yet |
| **P1b v1 features** | §A1 rows 2 to 9: Gate front door, budgets, ledger, owner-only approvals, network pairing, placement, CLI, MCP proxy | P1 merged | §A1 acceptance rows 2 to 9 on one machine | Revert PRs; Queen falls back to current behaviour |
| **P2 Single-machine dry run (v1 release)** | Gate plus drone plus Ollama plus a 2B to 4B model on one machine (the future Gate node). Routine #1 against a **fixture mailbox** first, then a real inbox **read-only with drafts off** (log only) for 7 days if the owner opts in, then drafts on | P1 merged; owner signs in to any mail or calendar provider themselves | Zero sends; drafts sensible; power and tok/s measured and recorded | `borgclaw uninstall` (removes service and user files, keeps `data/` as a backup); revoke tokens in the provider account |
| **P3 Two machines** | Pair one more drone by network code (USB stick in v1.1); WoL on the GPU box; first scout run (propose only) | P2 acceptance | Routing, WoL and revocation tested live | Revoke device certificates; uninstall drone |
| **P4 House** | Remaining machines by tier; optional compute VLAN; phone thin client; further routines one at a time | P3 acceptance; router plan approved by the owner | §10 network acceptance; a week of stable running | Export router config before changes and restore it; revoke devices |
| **P5 Self-maintaining** | Security loop and scout running on schedule | P4 stable | First security PR and first scout PR handled | Disable scheduled tasks in `policy.yaml` |
| **Later** | Go port of the Gate core (single static binary); wrap an open front end over the Gate API rather than inventing a new chat window; Android light drone experiment | Maintainer decides | n/a | n/a |

---

## 12. Open decisions before a v1 build

None of these is decided by this document.

1. Merge the privacy-sweep pull request first, or keep this docs branch stacked on it.
2. Rotate any hive secret that may have appeared in historical commits or old test scripts, and re-pair running Queens.
3. Maintainer go-ahead to implement P1 (security fixes) as ordinary pull requests, included compute only.
4. Machine inventory and which machine is the Gate node.
5. Whether to add a compute VLAN; VPN choice (router WireGuard or Tailscale app).
6. Whether to enable routine #1 against a real mailbox (owner signs in themselves; read, drafts and proposals only).
7. Optional paid code signing (Apple Developer ID, Windows) to remove OS warnings on the drone. Default: zero spend; right-click Open once.
8. Which agent system to use for the first one-setting test (Hermes Agent, a claw, T3 Code, or another OpenAI-compatible client).
9. ChatGPT reach (v1.1): yes or no to an inbound path from OpenAI. Default no; Claude Desktop works locally without it.
10. Front door choice: whether to evaluate agentgateway (Apache-2.0, single binary) as the Gate's proxy layer in v1.1 instead of growing a custom one.

---

## 13. Unknowns

Machine inventory; router capabilities; PAIR on CPU-only serving nodes and Intel Macs (NVIDIA pages disagree); real tokens per second and watts on a given house; Android drone viability; whether the existing autoresearch and self-improvement-scan tasks ever ran; ChatGPT Plus custom MCP support; real frontier tokens saved by handoff; the narrowest calendar write scope for routine #1. External survey URLs were checked on 29 November 2026 and were not all re-fetched on 30 November 2026.
