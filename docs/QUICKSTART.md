# BorgClaw Quickstart

**Time to first hive on one machine: about 15 minutes.**

## Prerequisites

- macOS or Linux (Windows: use `scripts/bootstrap.ps1`)
- Node.js 22+
- Go 1.22+ (builds the local drone binary)
- Docker (optional middleware stack)
- 8GB+ RAM, 10GB+ free disk

## First run (from the repo folder)

```bash
git clone https://github.com/akillies/borgclaw.git
cd borgclaw
./borgclaw start
```

This starts:

1. **Queen** on `http://127.0.0.1:9090` (loopback only by default)
2. **Local drone** on `http://127.0.0.1:9091` using the hive secret in `data/hive-identity.json`
3. **Docker middleware** when Docker is available (NATS, LiteLLM, ntfy)

Open the dashboard: `http://127.0.0.1:9090/dashboard`

View the hive secret once (file mode `0600`):

```bash
./borgclaw secret
```

## Verify

```bash
./borgclaw status
./borgclaw nodes
```

With auth (secret from `./borgclaw secret`):

```bash
SECRET=$(./borgclaw secret 2>/dev/null | tail -n +4 | head -1 | tr -d ' ')
curl -s -H "Authorization: Bearer $SECRET" http://127.0.0.1:9090/api/status | python3 -m json.tool
```

## Optional: middleware only

```bash
docker compose up -d
```

Services bind to loopback: LiteLLM `127.0.0.1:4000`, NATS `127.0.0.1:4222`, ntfy `127.0.0.1:2586`.

## Optional: full Assimilator bootstrap

Hardware detection, Ollama, models, and extra nodes:

```bash
bash scripts/bootstrap.sh --role queen --queen-ip 127.0.0.1
```

Uses this repo as `BORGCLAW_HOME` unless you set `BORGCLAW_HOME` yourself.

## LAN exposure (opt-in)

By default Queen, drones, Docker services, and Ollama should stay on loopback. To listen on all interfaces (for LAN drones or remote clients):

```bash
export BORGCLAW_BIND_LAN=1
./borgclaw start
```

Remote deploy with LAN-visible drones:

```bash
./borgclaw deploy 10.0.0.21 --lan
```

## Security defaults

- Every drone HTTP route requires the hive secret, except `GET /health` from loopback (liveness probe).
- Drones refuse to start without a configured secret.
- MCP tools cannot approve or reject governance items (owner uses dashboard or CLI).
- llama.cpp RPC worker mode requires `BORGCLAW_ENABLE_RPC_WORKER=1`.

## Law Two

Everything external is a draft until you approve it. Use the dashboard or `./borgclaw` CLI for approvals, not the MCP agent bridge.