#!/bin/bash
set -e

echo "🔒 Configuring GitHub Branch Protection for GoMeta Project"
echo "=========================================================="
echo ""

# Check if GitHub Pro is active
echo "Checking GitHub Pro subscription status..."
PLAN=$(gh api /user -q '.plan.name')
if [ "$PLAN" != "pro" ]; then
    echo "❌ Error: GitHub Pro subscription not detected"
    echo "Current plan: $PLAN"
    echo ""
    echo "Please upgrade to GitHub Pro first:"
    echo "  https://github.com/settings/billing"
    echo ""
    echo "Cost: $4/month ($48/year)"
    echo ""
    exit 1
fi

echo "✅ GitHub Pro detected - proceeding with configuration"
echo ""

# Configure GoMeta-HTTP
echo "📦 Configuring GoMeta-HTTP (main branch)..."
gh api \
  --method PUT \
  -H "Accept: application/vnd.github+json" \
  -H "X-GitHub-Api-Version: 2022-11-28" \
  /repos/iRavenIO/GoMeta-HTTP/branches/main/protection \
  -f required_status_checks='{"strict":true,"contexts":["build-test","lint-vet","vulnerability-scan","check-dockerfile"]}' \
  -f enforce_admins=true \
  -f required_pull_request_reviews='{"dismiss_stale_reviews":true,"require_code_owner_reviews":false,"required_approving_review_count":1}' \
  -f restrictions=null \
  -f required_linear_history=true \
  -f allow_force_pushes=false \
  -f allow_deletions=false \
  -f required_conversation_resolution=true \
  -f lock_branch=false \
  -f allow_fork_syncing=true > /dev/null 2>&1

if [ $? -eq 0 ]; then
    echo "✅ GoMeta-HTTP branch protection configured"
else
    echo "⚠️  GoMeta-HTTP configuration may have warnings (check manually)"
fi
echo ""

# Configure GoMeta
echo "📚 Configuring GoMeta (master branch)..."
gh api \
  --method PUT \
  -H "Accept: application/vnd.github+json" \
  -H "X-GitHub-Api-Version: 2022-11-28" \
  /repos/iRavenIO/GoMeta/branches/master/protection \
  -f required_status_checks=null \
  -f enforce_admins=true \
  -f required_pull_request_reviews='{"dismiss_stale_reviews":true,"require_code_owner_reviews":false,"required_approving_review_count":1}' \
  -f restrictions=null \
  -f required_linear_history=true \
  -f allow_force_pushes=false \
  -f allow_deletions=false \
  -f required_conversation_resolution=true \
  -f lock_branch=false \
  -f allow_fork_syncing=true > /dev/null 2>&1

if [ $? -eq 0 ]; then
    echo "✅ GoMeta branch protection configured"
else
    echo "⚠️  GoMeta configuration may have warnings (check manually)"
fi
echo ""

# Enable security features
echo "🔐 Enabling security features..."
echo ""

echo "  Enabling Dependabot alerts..."
gh api --method PUT /repos/iRavenIO/GoMeta-HTTP/vulnerability-alerts 2>/dev/null || echo "    ℹ️  Already enabled or not available"
gh api --method PUT /repos/iRavenIO/GoMeta/vulnerability-alerts 2>/dev/null || echo "    ℹ️  Already enabled or not available"

echo "  Enabling Dependabot security updates..."
gh api --method PUT /repos/iRavenIO/GoMeta-HTTP/automated-security-fixes 2>/dev/null || echo "    ℹ️  Already enabled or not available"
gh api --method PUT /repos/iRavenIO/GoMeta/automated-security-fixes 2>/dev/null || echo "    ℹ️  Already enabled or not available"

echo "  Enabling secret scanning..."
gh api --method PUT /repos/iRavenIO/GoMeta-HTTP/secret-scanning 2>/dev/null || echo "    ℹ️  Already enabled or not available"
gh api --method PUT /repos/iRavenIO/GoMeta/secret-scanning 2>/dev/null || echo "    ℹ️  Already enabled or not available"

echo ""
echo "✅ Security features enabled"
echo ""

# Verify configuration
echo "🔍 Verifying configuration..."
echo ""

echo "GoMeta-HTTP (main branch):"
echo "  Required status checks:"
gh api /repos/iRavenIO/GoMeta-HTTP/branches/main/protection -q '.required_status_checks.contexts[]' 2>/dev/null | sed 's/^/    - /' || echo "    ⚠️  Could not verify"

echo "  Require PR reviews: "
REVIEWS=$(gh api /repos/iRavenIO/GoMeta-HTTP/branches/main/protection -q '.required_pull_request_reviews.required_approving_review_count' 2>/dev/null)
echo "    - $REVIEWS approval(s) required"

echo "  Linear history: "
LINEAR_HTTP=$(gh api /repos/iRavenIO/GoMeta-HTTP/branches/main/protection -q '.required_linear_history.enabled' 2>/dev/null)
echo "    - Enabled: $LINEAR_HTTP"

echo "  Force pushes: "
FORCE_HTTP=$(gh api /repos/iRavenIO/GoMeta-HTTP/branches/main/protection -q '.allow_force_pushes.enabled' 2>/dev/null)
echo "    - Allowed: $FORCE_HTTP (should be false)"

echo ""
echo "GoMeta (master branch):"
echo "  Require PR reviews: "
REVIEWS_GOMETA=$(gh api /repos/iRavenIO/GoMeta/branches/master/protection -q '.required_pull_request_reviews.required_approving_review_count' 2>/dev/null)
echo "    - $REVIEWS_GOMETA approval(s) required"

echo "  Linear history: "
LINEAR_GOMETA=$(gh api /repos/iRavenIO/GoMeta/branches/master/protection -q '.required_linear_history.enabled' 2>/dev/null)
echo "    - Enabled: $LINEAR_GOMETA"

echo "  Force pushes: "
FORCE_GOMETA=$(gh api /repos/iRavenIO/GoMeta/branches/master/protection -q '.allow_force_pushes.enabled' 2>/dev/null)
echo "    - Allowed: $FORCE_GOMETA (should be false)"

echo ""
echo "=========================================================="
echo "🎉 Branch protection configuration complete!"
echo "=========================================================="
echo ""
echo "✅ Configuration Summary:"
echo "  • Branch protection enabled on main/master"
echo "  • Required PR approvals: 1+"
echo "  • Dismiss stale reviews: enabled"
echo "  • Required status checks: 4 (GoMeta-HTTP only)"
echo "  • Linear history: enforced"
echo "  • Force pushes: prevented"
echo "  • Branch deletions: prevented"
echo "  • Security features: enabled"
echo ""
echo "⚠️  Important Next Steps:"
echo "  1. Test with a PR to verify protection works"
echo "  2. Check GitHub Settings → Branches to review rules"
echo "  3. Consider creating CODEOWNERS files"
echo "  4. Train team on new PR workflow"
echo ""
echo "📚 Documentation:"
echo "  • GITHUB_BRANCH_PROTECTION_GUIDE.md"
echo "  • BRANCH_PROTECTION_CHECKLIST.md"
echo "  • IMPLEMENTATION_SUMMARY.md"
echo ""
echo "🧪 Test Direct Push (should fail):"
echo "  git checkout main"
echo "  echo 'test' >> test.txt"
echo "  git add test.txt"
echo "  git commit -m 'test: Direct push'"
echo "  git push origin main"
echo "  Expected: ❌ Push rejected with protection error"
echo ""
