<p align="center">
  <img src="docs/og-image.png" alt="Wolicode — Autonomous AI Web & App Builder by Wolinet" width="100%" />
</p>

# Wolicode — Autonomous AI Web & App Builder by Wolinet

**Wolicode** is an open-source, single-language **Go** platform (Laravel Go + Inertia React/TypeScript + Go AI Builder Agent) for autonomously designing, coding, verifying, and deploying full-stack web applications — powered natively by **Wolinet AI** (**Lango** & **Wolinex**) and **PostgreSQL**.

## Highlights

- **100% Pure Go Backend Stack:** Laravel Go (`web/`), built-in Go Reverb WebSockets (`reverb:start`), and Go AI Builder Agent (`builder/`) — zero PHP required.
- **Native Wolinet AI Integration:**
  - **Lango Gateway (`lango.wolinet.com/v1`):** All 16 Wolinet models (`Wolinet Cloud`, `Wolinet Max`, `Wolinet Pro Free`, `Wolinet Max Image`, `Wolinet Voice`, `Wolinet Embeddings`, etc.), embeddings & reranking, live web search/fetch/screenshot, virtual keys, and usage telemetry.
  - **Wolinex Platform (`wolinex.wolinet.com/api/v1`):** Reusable Skills, Sovereign MCP Hub, Knowledge/RAG Vector DB, Persistent Cross-Session Memories, Automations, and SSO.
- **Autonomous Multi-File Builds:** Plans architecture, writes modular React/TypeScript/Tailwind/shadcn/ui code, runs `npm install && npm run build` verification, and serves instant live previews.
- **PostgreSQL-First & Docker-Ready:** Multi-stage production Dockerfiles and `docker-compose.yml` with PostgreSQL 16, persistent volumes, and health checks.

## Architecture

```text
wolicode/
├── web/                    # Laravel Go web app + Inertia React UI + built-in Reverb
├── builder/                # Go autonomous AI builder agent
├── docs/                   # Documentation
├── docker-compose.yml      # PostgreSQL 16 + Wolicode Web + Wolicode Reverb + Wolicode Builder
├── .env.docker.example     # Docker Compose environment template
├── Makefile                # Build, test, and run helpers
└── LICENSE                 # WOLINET License
```

## Quick Start with Docker (PostgreSQL)

```bash
cp .env.docker.example .env
# Edit .env and set APP_KEY, POSTGRES_PASSWORD, WOLINET_API_KEY, and optional WOLINEX_API_KEY

docker compose up -d --build
```

Services started:
- **Wolicode Web UI:** `http://localhost:8003`
- **Wolicode Reverb (WebSockets):** `ws://localhost:8002`
- **Wolicode Builder Agent:** `http://localhost:8891`
- **PostgreSQL 16:** `localhost:5433`

## Local Development (Without Docker)

```bash
make build-web
make build-builder
make test

make start-reverb    # ws://127.0.0.1:8002
make start-builder   # http://127.0.0.1:8891
make start-web       # http://127.0.0.1:8003
```

## License

Released under the **WOLINET License** — see [LICENSE](LICENSE) for details.
