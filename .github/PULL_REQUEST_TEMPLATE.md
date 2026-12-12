## Summary

<!-- Describe what this pull request changes and why. -->

## Related Issue

Closes #

## Type of Change

- [ ] Bug fix (`fix:`)
- [ ] New feature (`feat:`)
- [ ] Refactor / performance (`refactor:` / `perf:`)
- [ ] Documentation (`docs:`)
- [ ] CI / build / tooling (`ci:` / `build:` / `chore:`)
- [ ] Security fix (`security:`)

## Core Architecture Impact

- [ ] Does this PR modify protected core architecture (`web/bootstrap`, `web/database/migrations`, `web/services/lango`, `web/services/wolinex`, `builder/internal/agent`, `builder/internal/executor`, `builder/internal/api`)?
  - If **yes**, explain backward compatibility and migration safety below:

## Verification Checklist

- [ ] `cd web && go test ./... && go vet ./...` passes
- [ ] `cd builder && go test ./... && go vet ./...` passes
- [ ] `cd web && npm run build` succeeds without errors
- [ ] No secrets, `.env` files, or API keys are included in this PR
- [ ] New source files include the standard header comment where applicable
- [ ] I agree that my contribution is licensed under the repository's **WOLINET License**
