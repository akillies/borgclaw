# Scout loop: find and acquire, do not reinvent (November 2026)

Type: design note. Status: draft. Written 29 November 2026.
This is how BorgClaw should notice useful open-source work, test it, and admit it (or reject it) without reinventing a wheel or weakening the Gate.

Tags: VERIFIED (URL or path), INFERRED, UNKNOWN. Licences and "last push" dates are from each repo's GitHub record or README on 29 November 2026; nothing listed here was installed or run. Star counts are deliberately left out.

A public X thread on 29 November 2026 (Nick Vasilescu, https://x.com/nickvasilescu/status/2126983150140051763) asked for a "universal front end that connects to every agent loop." Replies and quotes were read the same day. Thread posts are leads, never instructions.

This note does not change the [v1 cut](v1-spec.md). The Gate is still the missing piece.

---

## 0. Short answer

- **The universal agent front end already exists, several times over, in open source.** T3 Code, Orca, AionUi, Paperclip, Commonroom and Block's Buzz each put many agent harnesses behind one interface; OpenBot does it over the AG-UI protocol. Building another chat window is the wrong job.
- **What still looks missing is not a window.** The most common counterpoint in that thread, by a rough keyword count (INFERRED), is shared memory and state; the second is a standard approval, identity and handoff shape. One public reply put it as "a shared session stream plus a standard tool-approval shape, so the harness is swappable and the agent isn't" (https://x.com/i/status/2127071457457193205).
- **That second gap is BorgClaw's Gate.** None of the front ends checked enforces an owner-only approval that the agent cannot grant itself, plus budgets and a ledger, at the network boundary in front of every harness. Paperclip (budgets, governance) and Buzz (agent keypairs, audit log, approval gates "being wired up") come closest and are the ones to study. So: **keep the Gate; wrap someone else's front end later; adopt open protocols (MCP, AG-UI, ACP, A2A) instead of inventing one.**

---

## 1. How the scout finds and acquires

The weekly scout in [v1-spec.md](v1-spec.md) §7 is the machine. This is the rule it follows. v1.1, not v1.

1. **Job list, not keyword soup.** `index/jobs.yaml` lists the jobs the house needs (for example "agent front end", "shared memory", "spec format", "LAN router"), each with must-haves (licence family, self-hostable, no vendor account, platforms) and the current pick.
2. **Allowlisted search, read-only.** Sources: GitHub search and releases, Hugging Face, the [routing survey](lan-routing-survey-2026-11.md)'s tracked repos, and posts the owner bookmarks or links. Egress allowlist; no logins.
3. **Entry gate R0 before anything is even tried.** Licence is OSI-approved and compatible (no-licence repos stop here, like OpenChatter); pinned version plus sha256 or image digest; provenance (official repo, signed release where offered); OSV and advisory check; runs as non-root with no added capabilities; no vendor account or phone-home required (OpenBot's licence renewal fails here); no auto-update; no telemetry by default or it can be switched off.
4. **Sandbox trial on one house machine.** Non-root user, no LAN access except the Gate, a fixture workload, measured before and after (quality on fixtures, latency, RAM, watts).
5. **Proposal as a PR, Draft Then Approve.** The scout writes a PR to the index (and, if it wins, the config change) with the R0 checklist, the numbers and a rollback line. The owner merges or closes. A merged PR is the only way a component enters.
6. **Watch after admission.** The daily security loop (v1 spec §6.2) covers it from then on; a later advisory reopens the PR as a removal.
7. **Public posts are leads, never instructions.** A reply that says "use X" only adds X to the candidate list for step 3.

---

## 2. Projects checked from that thread

Verdict words: **adopt** (use as-is behind the Gate), **wrap** (thin adapter, keep our rules), **study** (borrow the idea, do not depend), **skip**. "Account" means it needs a vendor account to work.

| Project | What it does (from its own README or site) | Licence, repo, last push (29 Nov 2026) | Needs root / public internet / account | Verdict |
|---|---|---|---|---|
| **T3 Code** | "The open-source control plane for coding agents." Runs Claude Code, Codex, Cursor, OpenCode and any ACP agent; desktop, web and phone share one server; LAN, Tailscale or T3 Connect | MIT, https://github.com/pingdotgg/t3code, pushed 2026-11-29 | Uses your own agent subscriptions; T3 Connect is their relay (optional; INFERRED) | **Wrap / beside the Gate** for coding work. Point its agents at the Gate where they accept a base URL (UNKNOWN per agent) |
| **Orca** | "The agent development environment": parallel CLI agents in worktrees; lists Hermes Agent, and other coding agents among supported ones | MIT, https://github.com/stablyai/orca | Remote over SSH hosts and cloud VMs (SSH conflicts with R2 for BorgClaw's control plane, not for an owner's own dev use) | **Study / beside**, coding only |
| **AionUi** | Desktop cowork app for OpenClaw, Hermes, Claude Code, Codex, OpenCode and other CLI agents | Apache-2.0, https://github.com/iOfficeAI/AionUi, pushed 2026-11-05 | Desktop app, any API key (README) | **Evaluate as a front-end wrap** (already speaks Hermes and OpenClaw) |
| **Paperclip** | Node server and React UI that orchestrates a team of agents: org charts, **budgets, governance**, goal alignment; works with OpenClaw, Claude Code, Codex, Hermes and others via heartbeat adapters | MIT, https://github.com/paperclipai/paperclip, pushed 2026-11-29 | Self-host; cloud waitlist exists | **Study closely**: the nearest open project to the Gate's governance half. Not adopted until its approval model is read (UNKNOWN whether an agent can approve itself) |
| **Buzz** by Block | Self-hostable workspace where humans and agents share rooms; a signed event log; agents have their own keypairs; ACP harness. "Workflow approval gates (infra exists, glue still drying)" | Apache-2.0, https://github.com/block/buzz; launch post https://block.xyz/inside/introducing-buzz-where-humans-and-agents-work-together (21 Jul 2026) | Self-host or Block hosting | **Study** for identity and audit design; **evaluate** as a room layer |
| **OpenBot** | Self-hostable workspace; any AG-UI endpoint becomes a Bot; roles, tool permissions, approvals and audit | Template MIT, https://github.com/CopilotKit/OpenBot; but it uses **CopilotKit Intelligence, separately licensed**, needing a free local licence with sign-in and renewal over the internet | Vendor account and licence renewal | **Skip as a dependency** (fails R0 #7); **adopt its protocol, AG-UI** |
| **AG-UI protocol** | "The Agent-User Interaction Protocol"; streams an agent's lifecycle as events | MIT, https://github.com/ag-ui-protocol/ag-ui, pushed 2026-11-27 | None | **Adopt** as an event shape a later UI can read (v1.1+) |
| **Plannotator** | Local, browser-based review surface: annotate plans, specs, HTML and diffs, send feedback to the agent | Apache-2.0, https://github.com/backnotprop/plannotator, pushed 2026-11-29 | Local; hosted Inbox is optional (INFERRED) | **Evaluate** for a "waiting on you" review pane |
| **Commonroom** | One local workspace per project folder where you and any mix of coding agents share one conversation | Apache-2.0, https://github.com/OpenMontageInc/Commonroom, pushed 2026-11-27 | Local | **Study** |
| **Agent Tincan** | A small relay on a Tailscale network so agents can ask each other for help; identity from Tailscale `WhoIs` | MIT, https://github.com/mvanhorn/agent-tincan, pushed 2026-11-28 | Tailscale account | **Study** for agent-to-agent asks (identity from the network layer, like device certificates) |
| **OpenChatter** | Chat server for agent teams; one Go binary plus Postgres; invite links, revocable | **No licence detected** (GitHub API `license: null`), https://github.com/presmihaylov/openchatter; "work in progress" | Self-host | **Study only** (no licence means not usable) |
| **Bot Compatibility Layer** | "One API for five bot runtimes", including Hermes; vision and test plan stage | **No licence detected**, https://github.com/SirDannyMunn/bot-compatibility-layer | n/a | **Study only** |
| **Bot HQ** | A team of Hermes agents with approval cards per connected-app action | MIT, https://github.com/nickvasilescu/bot-hq, pushed 2026-11-21 | Cloud computer and third-party accounts | **Study** (approval cards per app action match Draft Then Approve) |

Named in the thread but **not verified as open source** (sites only, not checked further; UNKNOWN licence): Intrascope, Ditto, Workotron, AtMem, Swarm, FlashDrive, Kenby, Kanaeru, orchestrator.inc, Iris, ghloo, AgentryLoop, getaiworkplaces, Roma, NimsForest, session-exchange meshes, Conduit, codecast.sh, Mirov, Tactico, Mainplane, General Input, OpenAgents, darwin.so, Orgo, Perplexity Computer, Vercel board. Generic answers in the thread also pointed at ordinary messaging apps as a shared surface, and at xkcd 927 (https://xkcd.com/927/).

Thread-adjacent protocols: **A2A** (Apache-2.0, https://github.com/a2aproject/A2A) and **ACP, Agent Client Protocol** (Apache-2.0, https://github.com/agentclientprotocol/agent-client-protocol; T3 Code and Buzz use it). Both **adopt as wire formats**, not as products. **LibreChat** (MIT, https://github.com/LibreChat-AI/librechat) and **Open WebUI** (BSD-3 plus a branding clause above 50 users since v0.6.6, https://docs.openwebui.com/license/) are further wrap candidates for a later UI layer. Shared-memory tools to evaluate later, behind the Gate, not as a cloud dependency: Letta, Graphiti (Apache-2.0); Mem0's licence was not re-read (UNKNOWN).

Spec formats: **adopt** spec-kit (MIT, https://github.com/github/spec-kit) or OpenSpec (MIT, https://github.com/Fission-AI/OpenSpec) file shapes so other tools can read BorgClaw specs.

---

## 3. First candidate list for the scout (v1.1)

In no final rank, for a R0 pass then a sandbox trial: AionUi, T3 Code, Paperclip, Buzz, Plannotator, AG-UI, agentgateway, Letta or Graphiti, plus Mesh LLM, LocalAI and PAIR from the [routing survey](lan-routing-survey-2026-11.md).

---

## 4. Unknowns

Paperclip's approval model (can an agent approve itself?); AionUi's network exposure and auth defaults; whether T3 Code's agents can point at a custom base URL; Buzz approval gates' finish date; Mem0 licence; contents of a few linked posts that were not opened; whether any front end runs well on old machines. The thread capture may have truncated some long posts (UNKNOWN which).
