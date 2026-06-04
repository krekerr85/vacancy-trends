#!/usr/bin/env sh
# Apply GitHub repository ruleset: main/dev accept changes only via Pull Request.
# Requires: gh CLI, auth with repo admin (gh auth login).
#
# Usage: ./scripts/setup-branch-protection.sh [owner/repo]
#        default repo: current git remote origin

set -eu

REPO="${1:-}"
if [ -z "$REPO" ]; then
  REPO="$(gh repo view --json nameWithOwner -q .nameWithOwner 2>/dev/null || true)"
fi
if [ -z "$REPO" ]; then
  echo "Usage: $0 owner/repo   (or run inside a git repo with gh configured)" >&2
  exit 1
fi

RULESET_FILE=".github/rulesets/main-dev-pr-only.json"
if [ ! -f "$RULESET_FILE" ]; then
  echo "Missing $RULESET_FILE" >&2
  exit 1
fi

echo "Repository: $REPO"
echo "Applying ruleset from $RULESET_FILE ..."

# Update existing ruleset with same name, or create new one.
EXISTING_ID="$(gh api "repos/${REPO}/rulesets" --jq '.[] | select(.name=="main-dev-pr-only") | .id' 2>/dev/null | head -n1 || true)"

if [ -n "$EXISTING_ID" ]; then
  gh api "repos/${REPO}/rulesets/${EXISTING_ID}" --method PUT --input "$RULESET_FILE"
  echo "Updated ruleset id=${EXISTING_ID}"
else
  gh api "repos/${REPO}/rulesets" --method POST --input "$RULESET_FILE"
  echo "Created ruleset main-dev-pr-only"
fi

echo ""
echo "Done. Also enable required status check 'Branch policy' in ruleset UI if needed."
echo "Workflow: .github/workflows/branch-policy.yml enforces feature/* and fix/* on PRs."
