# Power first, then the Gate: a week-1 bake-off (draft, 30 November 2026)

Status: draft planning note. This is not permission to build, install, or wipe a disk, and it is not a release.
It sits beside [v1-spec.md](v1-spec.md). The v1 cut and the security gaps in that spec still stand. What changes here is the order of work.

Claims are tagged **VERIFIED** (path, commit or URL), **INFERRED** or **UNKNOWN**.

---

## 0. Why the order flips

The November 2026 v1 plan was fence-first: a Gate with owner-only approvals, a ledger, budgets and pairing, then daily use. That fence is still the right long-term shape. It is not, by itself, the feel of many agents using a whole home compute pool.

Until a bake-off has been run, the suggested order is (INFERRED, not a start-work order):

1. **Week 1:** one always-on home-base machine runs an agent harness, pointed at the house's local models through one OpenAI-compatible address. Three real jobs go through it. Measure what is fast and what is not.
2. **Week 2:** put the Gate in front (approvals, budgets, ledger, the owner-versus-agent credential split).

No Queen, drone or MCP code changes in this note.

---

## 1. A mixed household pool is many small computers, not one big computer

A typical mixed household (Mac, Windows, Linux; some old machines; some on WiFi) does not add up to one large model host. It adds up to several small ones.

Best use of that pool (INFERRED from the [routing survey](lan-routing-survey-2026-11.md), not from a new live test):

- Many agents in parallel on small local models.
- A frontier model only for the hard thinking.
- Deterministic jobs as approved scripts or cron, with no model.

Model sharding across a household is still immature, and it is the wrong first bet:

- exo's published speedups come from tensor parallelism over Thunderbolt 5 RDMA on Macs (VERIFIED https://github.com/exo-explore/exo). MLX says JACCL is "necessary for things like tensor parallelism" (VERIFIED https://ml-explore.github.io/mlx/build/html/usage/distributed.html). A trial of exo is worth considering only if the house later has two or more Thunderbolt 5 Macs (UNKNOWN, and not the default).
- llama.cpp RPC is "memory pooling, not compute scaling", and moving one worker to WiFi cut throughput about 10x (VERIFIED https://sharedllm.org/blog/llama-cpp-rpc-distributed-inference.html).

Those citations are the same ones already in the routing survey. This note does not add new measurements.

---

## 2. Home base and GPU worker are different jobs

A GPU worker with limited video memory (on the order of 8 GB) is a fast worker for roughly 7 to 8 billion-parameter class quantized models. It is not a host for large models. INFERRED from general knowledge of that memory class, not from a measurement in this repo.

The **home-base machine** is the one that runs the harness and stays on. That job needs little power. It may be a different machine from the GPU worker. Which machine should be home base is UNKNOWN until the owner says which one stays on all day, and what memory the candidates have.

---

## 3. Week-1 bake-off (design only)

Pick one strong, wired home-base machine. Run an agent harness on it. Point the harness at the other machines' local models through one OpenAI-compatible `/v1` address. Run three real jobs in a week and record latency, quality and what had to fall back to a frontier model. Default spend is zero.

Two harnesses fit the "one setting, OpenAI-compatible endpoint" path. Both were checked on 30 November 2026:

| Harness | Licence | Repo / last push | How it points at a local `/v1` endpoint |
|---|---|---|---|
| **Hermes Agent** | MIT (VERIFIED) | https://github.com/NousResearch/hermes-agent, pushed 30 November 2026 (VERIFIED GitHub API) | `model.provider: custom` and `model.base_url` for any server that implements `/v1/chat/completions` (VERIFIED https://hermes-agent.nousresearch.com/docs/integrations/providers) |
| **Pi** | MIT (VERIFIED) | https://github.com/earendil-works/pi, pushed 30 November 2026; latest release v1.7.0 on 27 November 2026 (VERIFIED GitHub API) | `models.json` can set `baseUrl` and `api: "openai-completions"` for Ollama, LM Studio, vLLM, SGLang and similar (VERIFIED https://docs.pi.dev/latest/models) |

Which is better on a mixed household pool is UNKNOWN. How either harness behaves when several local endpoints sit behind one address is also UNKNOWN until tried. The harness keeps its own loop, skills and memory; the house supplies models.

---

## 4. A workstation Linux install is not the harness

Omarchy is a Linux distribution by DHH: MIT licence, https://github.com/omacom/omarchy, https://omarchy.org. Latest release v4.5.0 was published 5 November 2026 (VERIFIED GitHub releases). It is based on Arch and uses the Hyprland compositor (VERIFIED: the v4.0.5 notes update Arch packages; the repo ships Hyprland configuration). The project calls itself "agentic Linux" and can set up a default coding agent on first boot (VERIFIED https://omarchy.org). That is still a workstation desktop, not a multi-agent system that pools house compute. A harness such as Hermes Agent or Pi would still run on top of it, or on a different always-on machine.

Wiping an existing Windows install is irreversible. Back up first. Prefer a second drive or a dual boot and live with it before replacing the current system. Omarchy's v4.0.0 notes offer a dual-boot install when free space is available and warn to turn off BitLocker; the site says the manual covers dual booting beside Windows (VERIFIED). A game layer on the GPU worker is a side benefit only.

---

## 5. Open questions (UNKNOWN)

- How much memory the likely home-base machine has, and which machine stays on all day.
- Hermes Agent or Pi on a mixed household pool.
- Harness behaviour with several local model endpoints behind one address.
- Whether exo is worth a later trial, and only if the house has two or more Thunderbolt 5 Macs.

None of those questions is answered by this document.
