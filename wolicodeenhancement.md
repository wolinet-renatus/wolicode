# Wolicode Enhancement Plan — Porting High-Value Modules from `coder/coder`

This document is an executable engineering plan to clone, adapt, and integrate high-value Go & TypeScript modules from [`github.com/coder/coder`](https://github.com/coder/coder) directly into **Wolicode** (`web/` Laravel Go + Inertia React/TS and `builder/` Go Gin AI Builder Agent).

---

## 1. License & Legal Compliance Gate (Read Before Cloning)

| Repository | License | Implication |
| --- | --- | --- |
| **Wolicode** | WOLINET License (MIT-style permissive, see `LICENSE`) | Permissive |
| **`coder/coder` (root & OSS packages)** | **AGPL-3.0** (`LICENSE`) | Strong network copyleft |
| **`coder/coder/enterprise/`** | **Proprietary** (`LICENSE.enterprise`) | **DO NOT CLONE OR COPY** |

**Required Compliance Action before merging cloned code:**
1. **Never touch `coder/coder/enterprise/`** — exclude it completely from sparse-checkout.
2. **Choose your licensing path** before releasing any binary containing directly ported `coder/coder` source code:
   - **Option A (Direct Source Port):** Relicense Wolicode (or the combined distribution) under **AGPL-3.0**, retain Coder's copyright headers and `LICENSE`, and document modifications in each ported package.
   - **Option B (Keep WOLINET Permissive License):** Keep Wolicode under `LICENSE`, and instead of copying `coder/coder` `.go` files verbatim, import permissively licensed upstream libraries (e.g., `github.com/creack/pty` MIT, `github.com/docker/docker` Apache-2.0) and implement the architecture cleanly.

---

## 2. Sparse-Checkout Staging Workflow

Do **not** clone `coder/coder`'s full history into `wolicode`. Use a shallow sparse-checkout into a git-ignored staging folder so you can diff, rewrite imports, and port package-by-package:

```bash
mkdir -p .tmp
git clone --depth 1 --filter=blob:none --sparse https://github.com/coder/coder.git .tmp/coder-upstream
cd .tmp/coder-upstream
git sparse-checkout set \
  archive \
  buildinfo \
  cryptorand \
  apiversion \
  httpmw \
  pty \
  support \
  aibridge \
  coderd/httpmw \
  coderd/workspaceapps \
  coderd/schedule \
  coderd/autobuild \
  .golangci.yaml \
  .golangci.new-code.yaml
```

> Add `.tmp/` to Wolicode's `.gitignore` so upstream staging files are never committed directly.

**Import & Dependency Adaptation Rules when porting any Go package:**
- Rewrite `github.com/coder/coder/v2/...` imports to `webby-builder/internal/...` (in `builder/`) or `app/...` (in `web/`).
- Replace `cdr.dev/slog` with Wolicode's existing logger (`webby-builder/internal/logging` / `logrus` in `builder/`, `go.laravel.com` logger in `web/`).
- Replace `coderd/database` calls with Wolicode's `go.laravel.com/model` PostgreSQL queries in `web/models/`.
- Remove any `coder/coder/v2/enterprise/...` references or build tags.

---

## 3. Phased Porting Roadmap

### Phase 1 — Security, Reliability & Core Utilities (Lowest Coupling, Immediate Value)

These packages have near-zero coupling to Coder's database/control-plane and drop straight into `builder/` and `web/`.

| Feature | Source in `coder/coder` | Target in `wolicode` | Value Added & Integration Points |
| --- | --- | --- | --- |
| **Hardened ZIP/Tar Extraction (Zip-Bomb & Symlink Defense)** | `archive/archive.go`<br>`archive/archive_test.go`<br>`archive/fs/` | `builder/internal/pkg/unzip/`<br>`web/handlers/builderproxy/builderproxy.go` | Replaces unbounded `io.Copy(outFile, rc)` in `builder/internal/pkg/unzip/unzip.go` and `ensureWorkspaceSeeded()` in `web/handlers/builderproxy/builderproxy.go` with strict max-decompressed-bytes, max-file-count, and symlink rejection. |
| **Cryptographic Random Helpers** | `cryptorand/strings.go`<br>`cryptorand/numbers.go`<br>`cryptorand/slices.go` | `builder/internal/pkg/cryptorand/`<br>`web/support/cryptorand/` | Safe CSPRNG token/key/workspace-ID generation (for builder keys, preview tokens, and scoped AI session keys). |
| **Build Info & Version Metadata** | `buildinfo/buildinfo.go` | `builder/internal/buildinfo/`<br>`web/support/buildinfo/` | Injects git commit, version, and build date via `-ldflags` in `Makefile` (`build-web`, `build-web-linux`, `build-builder`) and exposes them on `GET /` and health endpoints. |
| **API Version Negotiation** | `apiversion/apiversion.go` | `builder/internal/pkg/apiversion/` | Prevents breaking changes between `web/` and `builder/` when deploying rolling upgrades. |
| **Go Lint Quality Gates** | `.golangci.yaml`<br>`.golangci.new-code.yaml` | Root `.golangci.yaml`<br>`.golangci.new-code.yaml` | Enforces strict Go lint checks on newly added/modified code without requiring a rewrite of existing files. |

**Phase 1 Verification:**
```bash
cd builder && go test ./internal/pkg/...
cd ../web && go test ./...
make build-builder && make build-web
```

---

### Phase 2 — Production HTTP Middleware & Support Bundles

Hardens both `builder/internal/api/` (Gin) and `web/` (Laravel Go) for multi-tenant self-hosted deployments.

| Feature | Source in `coder/coder` | Target in `wolicode` | Value Added & Integration Points |
| --- | --- | --- | --- |
| **Panic Recovery & Security Headers** | `httpmw/recover.go`<br>`coderd/httpmw/csp.go`<br>`coderd/httpmw/hsts.go`<br>`coderd/httpmw/nostore.go`<br>`coderd/httpmw/csrf.go` | `builder/internal/api/middleware.go`<br>`web/bootstrap/` | Adds strict CSP, HSTS, `Cache-Control: no-store` on API/auth responses, and safe panic recovery with stack logging. |
| **Per-Client Rate Limiting, Real IP & Request ID** | `coderd/httpmw/ratelimit.go`<br>`coderd/httpmw/realip.go`<br>`coderd/httpmw/requestid.go`<br>`coderd/httpmw/prometheus.go` | `builder/internal/api/middleware.go`<br>`builder/internal/api/router.go` | Protects `/api/run`, `/api/build`, and `/api/chat` from abuse; attaches `X-Request-ID` across `web -> builder` proxy calls for end-to-end tracing. |
| **One-Click Support Bundle Diagnostics** | `support/support.go` | `web/commands/support_bundle.go`<br>`builder/internal/api/support.go` | Generates a sanitized ZIP diagnostics bundle (redacted `.env`, recent `web` & `builder` logs, PostgreSQL health, active workspace count, bounded dial timeouts) for self-hosters. |

**Phase 2 Verification:**
- Confirm `X-Request-ID` propagates from `web/handlers/builderproxy/builderproxy.go` to `builder/internal/api/middleware.go` logs.
- Test rate limiter returns `429 Too Many Requests` on burst calls to `/api/run`.
- Run `wolicode support:bundle` and verify secrets (`WOLINET_API_KEY`, `POSTGRES_PASSWORD`, `X-Server-Key`) are redacted.

---

### Phase 3 — Interactive Browser Terminal (PTY over WebSocket)

Gives every Wolicode project workspace a live shell directly inside the web IDE.

| Feature | Source in `coder/coder` | Target in `wolicode` | Value Added & Integration Points |
| --- | --- | --- | --- |
| **Cross-Platform PTY Engine** | `pty/pty.go`<br>`pty/pty_linux.go`<br>`pty/pty_other.go`<br>`pty/start.go`<br>`pty/start_other.go`<br>`pty/terminal.go`<br>`pty/terminal_other.go` | `builder/internal/pty/` | Spawns an interactive shell locked to `workspacePath` with resize (`TIOCSWINSZ`), clean process-group teardown on disconnect, and idle timeout. |
| **Builder WebSocket PTY Endpoint** | Adapted from `agent/` PTY stream handler | `builder/internal/api/terminal.go`<br>`builder/internal/api/router.go` | Adds `GET /api/terminal-workspace/:workspace_id` (WebSocket upgrade, authenticated by `ServerKeyAuth` + workspace path validation). |
| **Web Proxy + React Terminal UI** | `site/` xterm.js terminal panel pattern | `web/handlers/builderproxy/terminal.go`<br>`web/resources/js/components/WorkspaceTerminal.tsx` | Streams PTY bytes through `web/` (authenticating user ownership of `projectID`) to an `xterm.js` panel in the Wolicode workspace UI. |

**Phase 3 Verification:**
- Open a project in Wolicode, launch the terminal tab, run `ls`, `npm --version`, resize the browser pane, and verify no orphan shell processes remain after closing the tab.

---

### Phase 4 — Isolated Subdomain Live Previews & Session Security

Solves same-origin XSS risks and enables live HMR / full-stack dev server previews per project.

| Feature | Source in `coder/coder` | Target in `wolicode` | Value Added & Integration Points |
| --- | --- | --- | --- |
| **Subdomain App Router & URL Parser** | `coderd/workspaceapps/appurl/`<br>`coderd/workspaceapps/request.go`<br>`coderd/workspaceapps/preview.go` | `web/handlers/previewproxy/` | Routes `<project-id>.preview.<domain>` to the project's live dev server or built output without sharing cookies with the main Wolicode app origin. |
| **Cookie/Token Scoping & CORS Isolation** | `coderd/workspaceapps/cookies.go`<br>`coderd/workspaceapps/token.go`<br>`coderd/workspaceapps/cors/`<br>`coderd/workspaceapps/proxy.go`<br>`coderd/workspaceapps/stats.go` | `web/handlers/previewproxy/proxy.go`<br>`web/handlers/previewproxy/token.go` | Strips Wolicode session cookies before forwarding to user-generated apps; issues short-lived signed preview tokens only to trusted app links; tracks preview activity stats for auto-stop. |

**Phase 4 Verification:**
- Verify `document.cookie` inside a generated preview app on `<project-id>.preview.localhost` cannot read the main Wolicode session cookie.
- Verify Vite HMR WebSockets upgrade cleanly through the preview proxy.

---

### Phase 5 — Workspace Lifecycle, Container Sandboxing & Auto-Stop Scheduling

Replaces host-OS `os/exec` builds with isolated containers and automatic idle shutdown.

| Feature | Source in `coder/coder` | Target in `wolicode` | Value Added & Integration Points |
| --- | --- | --- | --- |
| **Auto-Start & Auto-Stop Scheduler** | `coderd/schedule/autostart.go`<br>`coderd/schedule/autostop.go`<br>`coderd/schedule/cron/`<br>`coderd/schedule/user.go`<br>`coderd/schedule/template.go` | `web/services/schedule/`<br>`web/handlers/cronjobs/cronjobs.go`<br>`web/commands/schedule.go` | Adds per-project idle TTL and default workspace schedule (e.g., auto-stop preview containers after 30 minutes of inactivity, auto-cleanup stale workspaces). |
| **Lifecycle Executor State Machine** | `coderd/autobuild/lifecycle_executor.go` | `web/jobs/workspace_lifecycle.go`<br>`builder/internal/api/workspace_cleanup.go` | Guarantees idempotent state transitions (`starting -> running -> stopping -> stopped`) and prevents race conditions between active AI builder sessions and cleanup jobs. |
| **Sandboxed Container Execution** | Inspired by Coder's Docker workspace templates (`examples/templates/docker`) | `builder/internal/executor/build.go`<br>`builder/internal/executor/sandbox.go` | Runs `npm install`, `npm run build`, and live dev servers inside per-project Docker containers with `--cpus`, `--memory`, non-root UID, and isolated filesystem mounts instead of host `os/exec`. |

**Phase 5 Verification:**
- Trigger a build in `builder/` and verify it runs inside a scoped container with resource limits.
- Leave a preview idle past its TTL and confirm the scheduler transitions it to `stopped` and frees container RAM.

---

### Phase 6 — AI Bridge: Zero-Key Workspaces, Key Pooling, SSE Interception & Cost Attribution

Upgrades Wolicode's AI layer (`builder/internal/agent/`, `web/services/lango/`, `web/services/wolinex/`) with Coder's battle-tested `aibridge` primitives.

| Feature | Source in `coder/coder` | Target in `wolicode` | Value Added & Integration Points |
| --- | --- | --- | --- |
| **Control-Plane AI Proxy & Scoped Credentials** | `aibridge/bridge.go`<br>`aibridge/passthrough.go`<br>`aibridge/credential/`<br>`aibridge/routing/` | `web/services/aibridge/` | Allows generated full-stack apps and sandboxed workspaces to call **Lango** & **Wolinex** via short-lived project-scoped proxy tokens — **zero raw `WOLINET_API_KEY` inside workspaces**. |
| **Circuit Breaker, Key Pool & In-Flight Tracking** | `aibridge/circuitbreaker/`<br>`aibridge/keypool/`<br>`aibridge/inflight.go` | `builder/internal/agent/circuit_breaker.go`<br>`web/services/lango/client.go` | Upgrades Wolicode's existing `circuit_breaker.go` with provider failover, key rotation/pooling, and live in-flight request cancellation when a user clicks Stop. |
| **SSE Streaming, Token Extractors & Usage Recorder** | `aibridge/sse/`<br>`aibridge/extractors/`<br>`aibridge/recorder/`<br>`aibridge/metrics/` | `web/services/aibridge/recorder.go`<br>`web/models/billing.go` | Accurately extracts prompt/completion/cached token usage from SSE streams and records per-user/per-project spend directly into PostgreSQL billing tables. |
| **MCP Proxy Interception** | `aibridge/mcp/`<br>`aibridge/intercept/` | `web/services/wolinex/client.go` | Centralizes MCP tool auth, audit logging, and policy checks between workspaces and Wolinex Sovereign MCP Hub. |

**Phase 6 Verification:**
- Inspect a generated workspace's environment and confirm no raw `WOLINET_API_KEY` exists.
- Run a streaming AI call through the bridge and verify token usage is recorded in PostgreSQL (`web/models/billing.go`) and attributed to the correct user & project.

---

## 4. What NOT to Clone from `coder/coder`

Skip these directories to avoid bloat, enterprise licensing conflicts, and mismatched architecture:

- `enterprise/` — Proprietary `LICENSE.enterprise` (strictly excluded).
- `provisioner/` & `provisionerd/` (Terraform engine) — Overkill for Wolicode; Wolicode builds web/app projects via Docker/templates, not arbitrary Terraform cloud VPCs.
- `tailnet/` & `vpn/` — WireGuard mesh networking is unnecessary when `web/` and `builder/` communicate over local/Docker/private VPC networks.
- `coderd/database/` (sqlc Postgres layer) — Wolicode already uses `go.laravel.com/model` in `web/models/`.
- `site/` (full React dashboard) — Wolicode already has its own Inertia React/Tailwind/shadcn UI in `web/resources/`; only port targeted UI components (like the xterm.js terminal widget).
- `dogfood/`, `offlinedocs/`, `helm/`, `scaletest/` — Coder-internal ops/docs infrastructure.

---

## 5. Master Implementation Checklist

- [ ] **0. License Decision:** Confirm AGPL-3.0 adoption (if cloning code verbatim) or MIT/clean-room mode, and add `.tmp/` to `.gitignore`.
- [ ] **1. Stage Upstream:** Run sparse-checkout of `github.com/coder/coder` into `.tmp/coder-upstream`.
- [ ] **2. Phase 1:** Port `archive/`, `cryptorand/`, `buildinfo/`, `apiversion/`, and `.golangci.new-code.yaml`; wire into `unzip.go`, `builderproxy.go`, and `Makefile`.
- [ ] **3. Phase 2:** Port `httpmw/` middlewares (rate limit, request ID, CSP/HSTS/no-store, recover) and `support/` bundle command.
- [ ] **4. Phase 3:** Port `pty/` into `builder/internal/pty/`, add WebSocket PTY route, and mount `xterm.js` in `web/resources/`.
- [ ] **5. Phase 4:** Port `coderd/workspaceapps/` proxy + cookie/token isolation for wildcard subdomain previews.
- [ ] **6. Phase 5:** Port `coderd/schedule/` + `coderd/autobuild/` lifecycle state machine and containerize `builder/internal/executor/build.go`.
- [ ] **7. Phase 6:** Port `aibridge/` (scoped credentials, keypool, SSE token extractors, recorder, MCP proxy) integrated with Lango & Wolinex.
- [ ] **8. Cleanup:** Remove `.tmp/coder-upstream` after all phases are merged and `make test` passes.
