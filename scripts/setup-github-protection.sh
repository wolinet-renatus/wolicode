#!/usr/bin/env bash
# Author: Renatus Bernardo, Wolinet AI
# Applies GitHub Branch Protection & Repository Governance settings for wolinet-renatus/wolicode.
# Supports either:
#   1) GitHub CLI (`gh`): `brew install gh && gh auth login && ./scripts/setup-github-protection.sh`
#   2) Pure `curl` with a Personal Access Token: `GITHUB_TOKEN=ghp_xxx ./scripts/setup-github-protection.sh`

set -euo pipefail

REPO="${1:-wolinet-renatus/wolicode}"
BRANCH="${2:-main}"

PROTECTION_PAYLOAD='{
  "required_status_checks": {
    "strict": true,
    "contexts": [
      "Go Web CI",
      "Go Builder CI",
      "Frontend Build",
      "Secret Scan (Gitleaks)",
      "Semantic PR Title"
    ]
  },
  "enforce_admins": true,
  "required_pull_request_reviews": {
    "dismiss_stale_reviews": true,
    "require_code_owner_reviews": true,
    "required_approving_review_count": 1,
    "require_last_push_approval": true
  },
  "restrictions": null,
  "required_linear_history": true,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "required_conversation_resolution": true
}'

REPO_SETTINGS_PAYLOAD='{
  "allow_squash_merge": true,
  "allow_merge_commit": false,
  "allow_rebase_merge": true,
  "delete_branch_on_merge": true,
  "allow_auto_merge": true
}'

api_call() {
  local method="$1"
  local endpoint="$2"
  local body="${3:-}"

  if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
    if [ -n "$body" ]; then
      printf '%s' "$body" | gh api -X "$method" "$endpoint" --input - >/dev/null
    else
      gh api -X "$method" "$endpoint" >/dev/null
    fi
    return 0
  fi

  if [ -n "${GITHUB_TOKEN:-}" ]; then
    local url="https://api.github.com/${endpoint}"
    if [ -n "$body" ]; then
      curl -fsSL -X "$method" "$url" \
        -H "Accept: application/vnd.github+json" \
        -H "Authorization: Bearer ${GITHUB_TOKEN}" \
        -H "X-GitHub-Api-Version: 2022-11-28" \
        -d "$body" >/dev/null
    else
      curl -fsSL -X "$method" "$url" \
        -H "Accept: application/vnd.github+json" \
        -H "Authorization: Bearer ${GITHUB_TOKEN}" \
        -H "X-GitHub-Api-Version: 2022-11-28" >/dev/null
    fi
    return 0
  fi

  echo "Error: Neither authenticated GitHub CLI (gh) nor GITHUB_TOKEN is available."
  echo ""
  echo "Option 1 (GitHub CLI):"
  echo "  brew install gh"
  echo "  gh auth login"
  echo "  ./scripts/setup-github-protection.sh"
  echo ""
  echo "Option 2 (No install needed — use a GitHub token with 'repo' scope):"
  echo "  GITHUB_TOKEN=ghp_your_token ./scripts/setup-github-protection.sh"
  exit 1
}

echo "==> Configuring repository merge & security settings for ${REPO}..."
api_call PATCH "repos/${REPO}" "$REPO_SETTINGS_PAYLOAD"

echo "==> Enabling vulnerability alerts and automated security fixes..."
api_call PUT "repos/${REPO}/vulnerability-alerts" || true
api_call PUT "repos/${REPO}/automated-security-fixes" || true

echo "==> Applying branch protection rules on ${REPO}:${BRANCH}..."
api_call PUT "repos/${REPO}/branches/${BRANCH}/protection" "$PROTECTION_PAYLOAD"

echo "==> Done! Branch protection and CODEOWNERS enforcement are now active on ${REPO}:${BRANCH}."
