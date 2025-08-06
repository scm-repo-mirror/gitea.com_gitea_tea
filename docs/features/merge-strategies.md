# Advanced Merge Strategies

The tea CLI provides sophisticated merge strategies that go beyond traditional merge, rebase, and squash operations. These advanced strategies use intelligent analysis, policy-based rules, and workflow automation to optimize your pull request merge process.

## Overview

The `tea pulls merge-strategies` command suite provides:
- **Smart Merge Selection**: AI-driven strategy selection based on PR characteristics
- **Batch Merge Operations**: Merge multiple PRs with different strategies and validation
- **Policy-Based Merging**: Rule-driven merge decisions with comprehensive validation
- **Pre-Merge Validation**: Comprehensive checks before merging
- **Workflow Automation**: Multi-step merge processes with rollback capabilities

## Commands

### Smart Merge

```bash
tea pulls merge-strategies smart <pr-index> [options]
```

Intelligently selects the optimal merge strategy based on PR characteristics like commit count, branch naming patterns, and change complexity.

#### Strategy Selection Logic

| Condition | Strategy | Reason |
|-----------|----------|---------|
| Single commit | `rebase` | Clean linear history without merge commits |
| 10+ commits | `squash` | Maintain clean history for large changes |
| Feature branch (`feature/*`) | `squash` | Consolidate feature development |
| Hotfix branch (`hotfix/*`) | `merge` | Preserve traceability for critical fixes |
| Default | `merge` | Safe fallback option |

#### Usage Examples

```bash
# Smart merge with explanation
tea pulls merge-strategies smart 123 --explain

# Dry run to see selected strategy
tea pulls merge-strategies smart 123 --dry-run

# Smart merge with custom fallback
tea pulls merge-strategies smart 123 --fallback-strategy squash

# Smart merge with branch cleanup
tea pulls merge-strategies smart 123 --delete-branch
```

#### Advanced Options

```bash
# Custom strategy selection rules
tea pulls merge-strategies smart 123 --strategy-rules commit-based

# Override with custom title and message
tea pulls merge-strategies smart 123 --title "feat: new user interface" --message "Implements responsive design system"
```

### Batch Merge

```bash
tea pulls merge-strategies batch <pr-indices...> [options]
tea pulls merge-strategies batch --all-ready [options]
```

Merge multiple pull requests efficiently with advanced validation and error handling.

#### Batch Strategies

```bash
# Merge all ready PRs with smart strategy selection
tea pulls merge-strategies batch --all-ready --strategy smart

# Merge specific PRs with error tolerance
tea pulls merge-strategies batch 123 124 125 --continue-on-error

# Batch merge with branch cleanup
tea pulls merge-strategies batch --all-ready --delete-branches

# Dry run batch merge
tea pulls merge-strategies batch --all-ready --dry-run
```

#### Filtering Options

```bash
# Filter by approval status
tea pulls merge-strategies batch --filter approved --strategy smart

# Filter by passing checks
tea pulls merge-strategies batch --filter passing-checks --strategy rebase

# Filter by specific branch pattern  
tea pulls merge-strategies batch --filter specific-branch=feature/* --strategy squash
```

#### Concurrency Control

```bash
# Control concurrent merge operations
tea pulls merge-strategies batch --all-ready --max-concurrent 2

# Sequential processing for safety
tea pulls merge-strategies batch 123 124 125 --max-concurrent 1
```

### Policy-Based Merging

Policy-based merging allows you to define and enforce merge rules based on multiple criteria.

#### Available Policies

| Policy | Description | Requirements |
|--------|-------------|--------------|
| `strict` | Strict policy for critical branches | 2+ reviews, CI passing, up-to-date branch |
| `standard` | Standard policy for most development | 1+ review, CI passing |
| `permissive` | Flexible policy for internal/experimental | No requirements |

#### List Policies

```bash
tea pulls merge-strategies policy list
```

Output:
```
📋 Available merge policies:

🔹 strict
   Description: Strict policy requiring reviews and passing checks
   Required reviews: 2
   Require CI checks: true
   Allowed strategies: [merge rebase]

🔹 standard  
   Description: Standard policy with basic requirements
   Required reviews: 1
   Require CI checks: true
   Allowed strategies: [merge squash rebase]

🔹 permissive
   Description: Permissive policy allowing most merges
   Required reviews: 0
   Require CI checks: false
   Allowed strategies: [merge squash rebase rebase-merge]
```

#### Apply Policies

```bash
# Apply strict policy to specific PRs
tea pulls merge-strategies policy apply 123 124 --policy strict

# Apply to all eligible PRs
tea pulls merge-strategies policy apply --all-eligible --policy standard

# Dry run policy application
tea pulls merge-strategies policy apply --all-eligible --policy strict --dry-run

# Override failing checks (use carefully)
tea pulls merge-strategies policy apply 123 --policy strict --override-checks
```

#### Policy Validation

```bash
# Validate PR against policy
tea pulls merge-strategies policy validate 123 --policy strict

# Detailed validation with verbose output
tea pulls merge-strategies policy validate 123 124 125 --policy standard --verbose
```

Example validation output:
```
🔍 Validating against policy: standard

📋 PR #123 validation results:
  ✅ Passes policy requirements

📋 PR #124 validation results:  
  ❌ Does not meet policy requirements
  🚨 Issues:
    - Requires 1 reviews, has 0
    - CI checks are failing
  💡 Suggestions:
    - Request review from team members
    - Fix failing CI checks before merging
```

### Pre-Merge Validation

Comprehensive validation before merging to prevent issues.

```bash
tea pulls merge-strategies validate <pr-index> [options]
```

#### Validation Types

```bash
# Complete validation (default)
tea pulls merge-strategies validate 123

# Specific validation types
tea pulls merge-strategies validate 123 --checks conflicts,reviews,ci

# With fix suggestions
tea pulls merge-strategies validate 123 --suggest-fixes

# Auto-fix resolvable issues
tea pulls merge-strategies validate 123 --auto-fix
```

#### Validation Checks

| Check Type | Description | Auto-Fixable |
|------------|-------------|--------------|
| `conflicts` | Merge conflicts with target branch | ❌ |
| `reviews` | Review approval status | ❌ |
| `ci` | CI/CD check status | ❌ |
| `dependencies` | Dependent PR status | ❌ |

Example validation output:
```
🔍 Validating PR #123 for merge readiness...

📋 Validation Results for PR #123:
  ❌ Not ready for merge

🚨 Issues that must be resolved:
  - PR has merge conflicts
  - No approved reviews

⚠️  Warnings:
  - CI checks are still running

💡 Suggestions:
  - Rebase branch on latest target branch  
  - Request review from team members
  - Wait for CI checks to complete
```

### Workflow-Based Merging

Execute predefined merge workflows for consistent processes.

#### Available Workflows

```bash
tea pulls merge-strategies workflow list
```

Output:
```
📋 Available merge workflows:

🔹 standard
   Description: Standard merge workflow with validation
   Steps: [validate, wait-for-checks, merge, cleanup]

🔹 strict
   Description: Strict workflow with comprehensive checks  
   Steps: [validate, review-check, ci-check, conflict-check, merge, verify, cleanup]

🔹 batch-release
   Description: Batch merge workflow for releases
   Steps: [group-by-type, validate-all, merge-hotfixes, merge-features, create-release]
```

#### Execute Workflows

```bash
# Execute standard workflow
tea pulls merge-strategies workflow execute standard 123 124

# Execute with rollback on failure
tea pulls merge-strategies workflow execute strict 123 --rollback-on-failure

# Resume interrupted workflow
tea pulls merge-strategies workflow execute standard 123 --resume
```

## Integration Patterns

### CI/CD Pipeline Integration

```bash
# Smart merge in CI pipeline
#!/bin/bash
PR_NUMBER=${GITHUB_PR_NUMBER}

# Validate before merge
tea pulls merge-strategies validate ${PR_NUMBER} --checks all
if [ $? -ne 0 ]; then
    echo "Validation failed, blocking merge"
    exit 1
fi

# Smart merge with cleanup
tea pulls merge-strategies smart ${PR_NUMBER} --delete-branch
```

### Release Management

```bash
# Batch merge for release preparation
#!/bin/bash

# Get all approved feature PRs
tea pulls merge-strategies batch --filter approved \
  --strategy squash \
  --delete-branches \
  --continue-on-error

# Apply strict policy to release PRs  
tea pulls merge-strategies policy apply --all-eligible \
  --policy strict
```

### Repository-Specific Policies

```bash
# Main branch - strict policy
if [[ "$TARGET_BRANCH" == "main" ]]; then
    tea pulls merge-strategies policy apply ${PR_NUMBER} --policy strict
# Development branch - standard policy
elif [[ "$TARGET_BRANCH" == "develop" ]]; then
    tea pulls merge-strategies policy apply ${PR_NUMBER} --policy standard
# Feature branches - permissive
else
    tea pulls merge-strategies policy apply ${PR_NUMBER} --policy permissive
fi
```

## Best Practices

### Strategy Selection Guidelines

1. **Single Commits**: Use `rebase` for clean history
2. **Feature Development**: Use `squash` to consolidate work
3. **Hotfixes**: Use `merge` to preserve traceability
4. **Large Changes**: Use `squash` to reduce noise
5. **Integration**: Let smart merge decide based on context

### Policy Configuration

1. **Critical Branches**: Use `strict` policy for main/production branches
2. **Development**: Use `standard` policy for active development branches  
3. **Experimental**: Use `permissive` policy for feature/experimental branches
4. **Custom Policies**: Define project-specific rules as needed

### Batch Operations

1. **Group by Type**: Batch similar PRs together (features, bugfixes, etc.)
2. **Error Handling**: Use `--continue-on-error` for large batches
3. **Concurrency**: Limit concurrent operations to avoid conflicts
4. **Validation**: Always validate before batch operations

### Validation Workflows

1. **Pre-Commit**: Validate PRs before manual review
2. **Pre-Merge**: Final validation before merging
3. **Automated**: Integrate with CI/CD pipelines
4. **Manual**: Use for complex or critical changes

## Troubleshooting

### Common Issues

| Issue | Cause | Solution |
|-------|-------|----------|
| Smart merge confidence low | Ambiguous PR characteristics | Use `--fallback-strategy` or manual strategy |
| Policy validation fails | PR doesn't meet requirements | Address specific validation issues |
| Batch merge failures | Individual PR issues | Use `--continue-on-error` or fix PRs individually |
| Workflow interruption | System/network issues | Use `--resume` to continue from checkpoint |

### Error Recovery

```bash
# If smart merge fails, fall back to manual
tea pulls merge 123 --style merge

# If policy application fails, check validation
tea pulls merge-strategies policy validate 123 --verbose

# If batch merge partially fails, check results and retry
tea pulls merge-strategies batch --dry-run 124 125 126
```

### Debug Information  

```bash
# Get detailed strategy explanation
tea pulls merge-strategies smart 123 --explain --dry-run

# Verbose policy validation
tea pulls merge-strategies policy validate 123 --verbose

# Check workflow status
tea pulls merge-strategies workflow status
```

## Migration Guide

### From Basic Merge Commands

```bash
# Old: Basic merge
tea pulls merge 123

# New: Smart merge with intelligence
tea pulls merge-strategies smart 123

# New: Policy-based merge
tea pulls merge-strategies policy apply 123 --policy standard
```

### From Manual Processes

```bash
# Old: Manual validation and merge
git checkout feature-branch
git rebase main  
# ... manual checks ...
git checkout main
git merge feature-branch

# New: Automated workflow
tea pulls merge-strategies workflow execute standard 123
```

This advanced merge strategy system provides powerful tools for managing complex merge scenarios while maintaining code quality and repository hygiene.