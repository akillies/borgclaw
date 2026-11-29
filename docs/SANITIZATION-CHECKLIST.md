# BorgClaw — Sanitization Checklist

> **Purpose:** BorgClaw is open source (MIT). Your personal AI OS, your identity and your private projects are not. Use this checklist before you push a fork, open a pull request, or publish a deployment that started from your own working copy.

---

## THE RULE

BorgClaw is the infrastructure layer — compute, orchestration, routing, agents. It has no opinion about whose identity sits above it. Everything that makes it *your* BorgClaw rather than *anyone's* BorgClaw lives in your own private context layer, not in this repo.

**Ship:** Architecture, Queen service, agent structure, config schemas, bootstrap scripts, middleware stack, model routing logic, docs.

**Strip:** Real names, email addresses, family or client names, private project names, financial state, personal context, voice rules, entity data, home paths, hostnames and IDs.

---

## CHECKLIST

### 1. Agent `instructions.md` files — REVIEW EACH ONE

- [ ] Remove references to your private context files, priority queues and project names.
- [ ] Replace with a generic placeholder: *"[YOUR-PERSONAL-AI-OS context files go here — see INTEGRATION.md]"*
- [ ] Interest domains, voice rules and monitoring targets come from your own context layer; replace them with placeholders.

### 2. Agent `mcps.json` files — REVIEW EACH ONE

- [ ] Remove any hardcoded email addresses
- [ ] Remove any personal calendar IDs
- [ ] Replace with `YOUR_EMAIL_HERE`, `YOUR_CALENDAR_ID_HERE` placeholders
- [ ] Check for Drive folder IDs — strip and replace with placeholders

### 3. `config/models.json` — REVIEW

- [ ] Confirm no API keys are hardcoded (use env vars)
- [ ] Confirm model routing rules reference hardware profiles, not personal task types

### 4. `config/agents/` YAML files — REVIEW EACH ONE

- [ ] Strip budget values tied to your own finances
- [ ] Strip specific project names in task routing rules
- [ ] Ensure personal context pointers say `YOUR_CONTEXT_DIR`, not a real home path

### 5. `config/scheduled/` — REVIEW

- [ ] Replace personal scheduled-task content with generic examples showing the pattern
- [ ] Ensure no personal Gmail queries (real senders, clients, people) are in example configs

### 6. `.env` and `.env.example` — CRITICAL

- [ ] Confirm `.env` is in `.gitignore` — **NEVER commit this file**
- [ ] Keep `.env.example` to placeholders only, for example:
  ```
  ANTHROPIC_API_KEY=your_key_here
  OPENAI_API_KEY=your_key_here
  NATS_URL=nats://localhost:4222
  QUEEN_PORT=9090
  ```
- [ ] Never commit a real `HIVE_SECRET`, test script with a pasted secret, or a `data/hive-identity.json`

### 7. Scripts and binaries — REVIEW

- [ ] Strip hardcoded paths pointing to your home folder or machine layout
- [ ] Remove personal hostnames
- [ ] Never commit compiled binaries; they embed absolute build paths (`/Users/<you>/...`). Build in CI or locally and keep them out of git.

### 8. Private notes directories — **DO NOT SHIP**

- [ ] Keep handoff notes, private strategy and personal context in a git-ignored folder (for example `.internal/`) and confirm it is in `.gitignore`

### 9. `research/`, `assets/`, `README.md` — REVIEW

- [ ] No personal context, contact info, financial references or real hostnames
- [ ] Mockups and screenshots use example names and documentation IP ranges

---

## FINAL SCAN BEFORE PUSH

```bash
# Scan for personal identifiers (add your own names, projects and hostnames)
grep -rEi "your-name|your-email@|your-private-project|/Users/|/home/" . --include="*.md" --include="*.js" --include="*.json" --include="*.yaml"

# Scan for keys, working tree and full history
gitleaks git . --log-opts="--all" --redact
grep -r "sk-ant\|sk-\|AIza\|Bearer " . --include="*.js" --include="*.ts" --include="*.json" --include="*.env"

# Confirm .gitignore covers the essentials
grep -E "\.env|\.internal|node_modules" .gitignore

# Check commit author emails before publishing history
git log --all --format='%ae' | sort -u
```

Review every hit. Use a GitHub noreply address as your commit email if you do not want a personal address in public history.
