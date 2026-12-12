#!/usr/bin/env bash
# Author: Renatus Bernardo, Wolinet AI
# Applies GitHub Branch Protection & Repository Governance settings for wolinet-renatus/wolicode.
# Requires GitHub CLI (`gh`) authenticated with repo admin permissions: `gh auth login`.

set -euo pipefail

REPO="${1:-wolinet-renatus/wolicode}"
BRANCH="${2:-main}"

if ! command -v gh >/dev/null 2>&1; then
  echo "Error: GitHub CLI (gh) is not installed. Install via: brew install gh"
  exit 1
fi

echo "==> Configuring repository merge & security settings for ${REPO}..."
gh api -X PATCH "repos/${REPO}" \
  -f allow_squash_merge=true \
  -f allow_merge_commit=false \
  -f allow_rebase_merge=true \
  -f delete_branch_on_merge=true \
  -f allow_auto_merge=true >/dev/null

echo "==> Enabling vulnerability alerts and automated security fixes..."
gh api -X PUT "repos/${REPO}/vulnerability-alerts" >/dev/null || true
gh api -X PUT "repos/${REPO}/automated-security-fixes" >/dev/null || true

echo "==> Applying branch protection rules on ${REPO}:${BRANCH}..."
gh api -X PUT "repos/${REPO}/branches/${BRANCH}/protection" \
  --input - <<'JSON'
{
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
}
JSON

echo "==> Done! Branch protection and CODEOWNERS enforcement are now active on ${REPO}:${BRANCH}."
