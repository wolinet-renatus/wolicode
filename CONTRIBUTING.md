# Contributing to Wolicode

Thank you for contributing to **Wolicode** — the open-source Go autonomous AI web & app builder by **Wolinet AI**!

## Core Architecture Protection Policy

To keep Wolicode fast, reliable, and consistent across releases, the following **Core Architecture** directories are protected via `.github/CODEOWNERS` and branch protection rules:

- `web/bootstrap/`, `web/routes/`, `web/database/migrations/`, `web/models/`
- `web/services/lango/`, `web/services/wolinex/`
- `web/handlers/auth/`, `web/handlers/admin/`, `web/handlers/builderproxy/`
- `builder/internal/agent/`, `builder/internal/executor/`, `builder/internal/api/`, `builder/internal/config/`
- `.github/`, `Dockerfile`, `docker-compose.yml`, `Makefile`, `LICENSE`

**Rules for Core Changes:**
1. Open an issue or RFC first before refactoring core architecture or changing database schemas.
2. All PRs touching protected paths require explicit approval from `@wolinet-renatus` (CODEOWNER).
3. Direct pushes to `main` are disabled; all changes merge via reviewed pull requests with passing CI.

## Development Workflow

1. Fork the repository and create a feature branch from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
2. Run builds and tests locally before opening a PR:
   ```bash
   make build-builder
   make build-web
   make test
   cd web && npm run build
   ```
3. Use [Conventional Commits](https://www.conventionalcommits.org/) for PR titles (enforced by CI):
   - `feat(builder): add ...`
   - `fix(web): resolve ...`
   - `docs: update ...`
   - `security: harden ...`

## Licensing

By submitting a pull request, you agree that your contributions will be licensed under the repository's **WOLINET License** ([LICENSE](LICENSE)).
