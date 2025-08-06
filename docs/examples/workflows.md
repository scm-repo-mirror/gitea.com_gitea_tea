# Workflow Examples

Common workflow patterns and best practices using tea.

## Development Workflows

### Feature Development Workflow

```bash
# 1. Create and checkout feature branch
git checkout -b feature/user-authentication
git push -u origin feature/user-authentication

# 2. Make changes and commit
git add .
git commit -m "feat: add user authentication system"
git push

# 3. Create PR with template
tea pulls create --template feature \
  --title "feat: user authentication system" \
  --body "Implements OAuth2 and JWT authentication"

# 4. Monitor PR status
tea pulls dashboard

# 5. Smart merge when ready
tea pulls merge-strategies smart 123
```

### Hotfix Workflow

```bash
# 1. Create hotfix from main
git checkout main
git checkout -b hotfix/security-fix
git push -u origin hotfix/security-fix

# 2. Make critical fix
git add security-fix.patch
git commit -m "fix: patch critical security vulnerability"
git push

# 3. Create urgent PR
tea pulls create \
  --title "🚨 SECURITY: Fix critical vulnerability" \
  --body "**URGENT**: Patches CVE-2024-XXXX" \
  --assignee security-team

# 4. Fast-track merge
tea pulls merge-strategies policy apply 123 --policy permissive
tea pulls merge 123 --style merge  # Preserve merge commit for traceability
```

## Release Management

### Preparing a Release

```bash
# 1. Create release branch
git checkout -b release/v1.2.0
git push -u origin release/v1.2.0

# 2. Update version and changelog
echo "v1.2.0" > VERSION
tea pulls create --title "Release v1.2.0" --body "$(cat CHANGELOG.md)"

# 3. Batch merge all ready features
tea pulls merge-strategies batch --all-ready --strategy squash

# 4. Create release
tea releases create v1.2.0 \
  --title "Version 1.2.0" \
  --body "$(cat RELEASE_NOTES.md)" \
  --prerelease
```

### Post-Release Cleanup

```bash
# Clean up merged branches
tea pulls clean

# Close milestone
tea milestones close "v1.2.0"

# Create next milestone
tea milestones create "v1.3.0" --due-date "2024-09-01"
```

## Team Collaboration

### Code Review Workflow

```bash
# 1. Assign reviewers automatically
tea pulls assign-reviewers 123 --auto

# 2. Monitor review status
tea pulls status 123 --watch

# 3. Address feedback
git add fixes.patch
git commit -m "fix: address review feedback"
git push

# 4. Auto-merge when approved
tea pulls automerge 123 --style squash --delete-branch
```

### Team Onboarding

```bash
# 1. Create team for new project
tea teams create frontend-team --description "Frontend developers"

# 2. Add team members
tea teams add-member frontend-team alice
tea teams add-member frontend-team bob
tea teams add-member frontend-team carol

# 3. Grant repository access
tea teams add-repo frontend-team web-app --permission write
tea teams add-repo frontend-team mobile-app --permission write

# 4. Set up team webhooks
tea pulls webhooks create --template team-notification \
  --url https://chat.company.com/webhooks/frontend
```

## Dependency Management

### Complex PR Dependencies

```bash
# 1. Create infrastructure PR
tea pulls create --title "infra: database migration"
# PR #100 created

# 2. Create dependent backend PR
tea pulls create --title "backend: new user endpoints"
tea pulls depends add 101 100  # PR 101 depends on PR 100
# PR #101 created

# 3. Create dependent frontend PR
tea pulls create --title "frontend: user management UI"
tea pulls depends add 102 101  # PR 102 depends on PR 101
# PR #102 created

# 4. Visualize dependency graph
tea pulls depends graph --format mermaid

# 5. Merge in correct order
tea pulls merge 100          # Infrastructure first
tea pulls merge 101          # Backend second
tea pulls merge 102          # Frontend last
```

## Automation Workflows

### CI/CD Integration

```bash
# 1. Set up CI/CD webhook
tea pulls webhooks create --template ci-cd \
  --url https://ci.company.com/webhook \
  --events pull_request,push

# 2. Configure secrets
tea actions secrets create DATABASE_URL "postgresql://..."
tea actions secrets create API_KEY "secret-key-value"

# 3. Set variables
tea actions variables set ENVIRONMENT "production"
tea actions variables set LOG_LEVEL "info"

# 4. Monitor CI status
tea pulls status 123 --watch --fail-fast
```

### Automated Quality Checks

```bash
# 1. Create quality gate webhook
tea webhooks create --url https://quality.company.com/webhook \
  --events pull_request \
  --secret "webhook-secret"

# 2. Set up auto-merge with policy
tea pulls merge-strategies policy apply 123 --policy strict

# 3. Monitor until ready
tea pulls wait 123 --timeout 30m

# 4. Smart merge when all checks pass
tea pulls merge-strategies smart 123
```

## Troubleshooting Workflows

### Failed PR Investigation

```bash
# 1. Check PR status and history
tea pulls 123
tea pulls status 123 --verbose

# 2. Check CI/CD logs
tea pulls checks 123

# 3. Retry failed checks
tea pulls retry 123

# 4. Check dependencies
tea pulls depends list 123
tea pulls depends check 123

# 5. Fix and update
git add fix.patch
git commit -m "fix: resolve CI failures"
git push
tea pulls trigger 123  # Trigger new CI run
```

### Repository Maintenance

```bash
# 1. Find stale PRs
tea pulls list --state all --format json | \
  jq '.[] | select(.updated_at < "2024-01-01")' | \
  jq -r '.number'

# 2. Bulk close stale PRs
tea pulls bulk close --filter stale --dry-run  # Preview first
tea pulls bulk close --filter stale

# 3. Clean up merged branches
tea pulls clean --remote

# 4. Archive old milestones
tea milestones list --state closed | \
  grep "2023" | \
  xargs -I {} tea milestones delete {}
```

## Performance Optimization

### Large Repository Workflows

```bash
# 1. Use filtered operations
tea pulls list --limit 50 --sort updated

# 2. Batch operations efficiently
tea pulls bulk label --filter "state:open,updated:<30d" --add stale

# 3. Use analytics for insights
tea pulls analytics --time-range 90d --format json > metrics.json

# 4. Monitor with dashboard
tea pulls dashboard --auto-refresh --filter important
```

These workflows demonstrate how to effectively use tea's advanced features for various development scenarios.