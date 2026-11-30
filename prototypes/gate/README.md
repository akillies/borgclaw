# Gate prototype (design check)

A small, stdlib-only Go sketch of the BorgClaw Gate described in [`docs/roadmap/v1-spec.md`](../../docs/roadmap/v1-spec.md) §A7.

It is not the production Gate, and it is not wired into Queen, the drone, or the MCP server. It exists so the owner-versus-agent rules can be tested in isolation:

- OpenAI-compatible `POST /v1/chat/completions` with a per-agent token
- a hash-chained ledger line per call
- budget pause (HTTP 429)
- agents may request an approval; they cannot approve, reject or resume
- anyone authenticated may halt; only the owner credential may resume

```bash
go test ./...
```

Six tests should pass. Demo wiring (not for any real network) reads `UPSTREAM`, `OWNER_TOKEN` and `AGENT_TOKEN` from the environment and listens on `127.0.0.1:4000`. Production still needs out-of-band owner confirmation and mutual TLS, which this sketch does not implement.
