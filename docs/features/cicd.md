# Tea CLI CI/CD Integration Features

This document details the comprehensive CI/CD integration features added to the tea CLI tool for enhanced pull request workflow management.

## 🚀 Overview

The CI/CD integration provides comprehensive pipeline monitoring, build triggering, and status management capabilities for pull requests, transforming tea CLI into a complete DevOps workflow tool.

## 📊 Status Monitoring Commands

### `tea pulls status <pr-index>`

Monitor CI/CD pipeline status for pull requests with real-time updates and detailed insights.

#### Basic Usage
```bash
# Show current CI/CD status
tea pulls status 123

# Watch status changes in real-time
tea pulls status 123 --watch

# Show verbose status information
tea pulls status 123 --verbose

# Show only failing checks
tea pulls status 123 --failing-only
```

#### Features
- **Real-time Monitoring**: Watch status changes with live updates
- **Comprehensive Overview**: Overall status with individual check details
- **Failure Focus**: Filter to show only failing checks
- **Timeout Control**: Configurable monitoring timeout
- **Visual Indicators**: Clear status icons and formatting

#### Output Example
```
CI/CD Status for PR #123: Add new authentication feature
Branch: feature/auth -> main
Commit: a1b2c3d4

Overall Status: ✅ SUCCESS
Total Checks: 4

Individual Checks:
==================
✅ continuous-integration/build
✅ continuous-integration/test
✅ security/vulnerability-scan
⚠️  code-quality/lint - 2 warnings found
```

### `tea pulls wait <pr-index>`

Wait for CI/CD checks to complete before proceeding with other operations.

#### Usage Options
```bash
# Wait for all checks to complete
tea pulls wait 123

# Wait with custom timeout (default: 30 minutes)
tea pulls wait 123 --timeout 600

# Exit immediately on first failure
tea pulls wait 123 --fail-fast

# Show detailed progress
tea pulls wait 123 --verbose

# Custom check interval
tea pulls wait 123 --interval 15
```

#### Features
- **Intelligent Waiting**: Monitors check completion with configurable intervals
- **Fail-Fast Mode**: Exit immediately when any check fails
- **Progress Tracking**: Real-time progress updates with elapsed time
- **Timeout Management**: Configurable timeout with clear error messages
- **Verbose Logging**: Detailed status updates during wait

### `tea pulls checks <pr-index>`

List and analyze all CI/CD checks for comprehensive pipeline insight.

#### Usage Examples
```bash
# List all checks
tea pulls checks 123

# Filter by check state
tea pulls checks 123 --state pending
tea pulls checks 123 --state failure

# Show target URLs for checks
tea pulls checks 123 --show-urls

# Different output formats
tea pulls checks 123 --format json
tea pulls checks 123 --format yaml
```

#### Features
- **Comprehensive Listing**: All checks with detailed information
- **State Filtering**: Filter by success, failure, pending, error, warning
- **URL Display**: Show target URLs for detailed check information
- **Multiple Formats**: Table, JSON, and YAML output formats
- **Detailed Metadata**: Check descriptions, timestamps, and context

## 🔧 Build Management Commands

### `tea pulls trigger <pr-index>`

Trigger or re-trigger CI/CD builds for pull requests.

#### Trigger Options
```bash
# Trigger all checks
tea pulls trigger 123

# Trigger specific context
tea pulls trigger 123 --context "continuous-integration/build"

# Force trigger even if checks are running
tea pulls trigger 123 --force

# Trigger and wait for completion
tea pulls trigger 123 --wait

# Custom timeout for waiting
tea pulls trigger 123 --wait --timeout 900
```

#### Features
- **Smart Triggering**: Detects already running checks (use --force to override)
- **Context Targeting**: Trigger specific check contexts
- **Wait Integration**: Optionally wait for triggered builds to complete
- **Status Feedback**: Clear confirmation and progress updates
- **Error Handling**: Graceful handling of trigger failures

### `tea pulls retry <pr-index>`

Retry failed CI/CD checks with intelligent failure detection.

#### Retry Operations
```bash
# Retry all failed checks
tea pulls retry 123

# Retry specific failed check
tea pulls retry 123 --context "continuous-integration/test"

# Retry and wait for completion
tea pulls retry 123 --wait

# Custom timeout
tea pulls retry 123 --wait --timeout 1200
```

#### Features
- **Failure Detection**: Automatically identifies failed checks
- **Selective Retry**: Retry specific failed contexts
- **Batch Processing**: Handle multiple failed checks efficiently
- **Wait Integration**: Monitor retry progress and completion
- **Progress Feedback**: Clear status updates and completion notifications

## 🏗️ Pipeline Management

### `tea pulls cicd <pr-index>`

Comprehensive CI/CD pipeline management with advanced analysis capabilities.

#### Pipeline Commands
```bash
# Access pipeline management
tea pulls cicd 123 pipeline

# Show pipeline summary
tea pulls cicd 123 pipeline --summary

# Display execution timeline
tea pulls cicd 123 pipeline --timeline

# Show pipeline logs (where available)
tea pulls cicd 123 pipeline --logs

# Filter by pipeline stage
tea pulls cicd 123 pipeline --filter build
tea pulls cicd 123 pipeline --filter test
```

#### CICD Subcommands
```bash
# All status monitoring commands are also available under cicd:
tea pulls cicd 123 status --watch
tea pulls cicd 123 wait --timeout 600
tea pulls cicd 123 checks --state failure
tea pulls cicd 123 trigger --force
tea pulls cicd 123 retry --wait
```

#### Features
- **Pipeline Overview**: Comprehensive pipeline visualization
- **Stage Grouping**: Organize checks by build stages (build, test, deploy, etc.)
- **Timeline Analysis**: Execution timeline with duration tracking
- **Log Integration**: Access to pipeline logs (when API supports it)
- **Stage Filtering**: Focus on specific pipeline stages

## 🔄 Enhanced Merge Integration

### Smart Merge with CI/CD Integration

The merge command now includes enhanced CI/CD integration for safer merges.

#### Enhanced Merge Options
```bash
# Wait for checks before merging
tea pulls merge 123 --wait-for-checks

# Custom timeout for check completion
tea pulls merge 123 --wait-for-checks --timeout 900

# Force merge despite failing checks
tea pulls merge 123 --force

# Auto-merge when checks pass
tea pulls merge 123 --auto

# Combined workflow
tea pulls merge 123 --wait-for-checks --auto --delete-branch
```

#### Enhanced Features
- **Pre-merge Validation**: Wait for all checks to pass before merging
- **Intelligent Timeouts**: Configurable wait times with progress feedback
- **Safety Checks**: Prevent merging with failing checks (unless forced)
- **Auto-merge Integration**: Enhanced auto-merge with check validation
- **Complete Workflow**: Branch cleanup and status monitoring integration

## 🎯 Workflow Examples

### Complete Feature Development Workflow

```bash
# 1. Create PR with auto-merge and reviewer assignment
tea pulls create \
  --title "feat: Add user authentication" \
  --auto-merge \
  --auto-reviewers \
  --template feature

# 2. Monitor CI/CD status
tea pulls status 123 --watch

# 3. If checks fail, retry specific failures
tea pulls retry 123 --context "continuous-integration/test"

# 4. Wait for all checks to complete
tea pulls wait 123 --verbose

# 5. Merge with check validation
tea pulls merge 123 --wait-for-checks --delete-branch
```

### Hotfix Deployment Workflow

```bash
# 1. Create urgent hotfix PR
tea pulls create \
  --title "hotfix: Critical security patch" \
  --reviewers security-team \
  --labels critical,security

# 2. Trigger all checks immediately
tea pulls trigger 124 --wait

# 3. Monitor pipeline status
tea pulls cicd 124 pipeline --timeline

# 4. Force merge if critical (after manual approval)
tea pulls merge 124 --force --delete-branch
```

### Quality Assurance Workflow

```bash
# 1. List PRs with CI/CD issues
tea pulls list --conflicts

# 2. Check detailed status for each problematic PR
tea pulls checks 125 --state failure --show-urls

# 3. Review pipeline summary
tea pulls cicd 125 pipeline --summary --filter test

# 4. Retry failed tests after fixes
tea pulls retry 125 --wait --verbose

# 5. Verify all checks pass
tea pulls status 125 --verbose
```

## ⚙️ Configuration and Integration

### CI/CD System Integration

The CI/CD features work with any CI/CD system that integrates with Gitea through commit statuses:

- **Gitea Actions**: Native integration with Gitea's built-in CI/CD
- **Jenkins**: Via Gitea webhook integration
- **GitHub Actions**: When using Gitea with GitHub Actions
- **GitLab CI**: Through webhook and status API integration
- **Custom Systems**: Any system using Gitea's commit status API

### Status Context Patterns

The system recognizes common CI/CD patterns:

```yaml
Build Contexts:
  - continuous-integration/build
  - ci/build
  - build/*

Test Contexts:
  - continuous-integration/test
  - continuous-integration/unit-tests
  - ci/test
  - test/*

Quality Contexts:
  - continuous-integration/lint
  - code-quality/*
  - sonarqube/*

Security Contexts:
  - security/*
  - continuous-integration/security-scan

Deploy Contexts:
  - continuous-integration/deploy
  - deploy/*
  - heroku/*
```

### Environment Variables

Configure behavior with environment variables:

```bash
# Default timeout for check waiting (seconds)
export TEA_CICD_TIMEOUT=1800

# Default check interval (seconds)
export TEA_CICD_INTERVAL=30

# Enable verbose CI/CD logging
export TEA_CICD_VERBOSE=true

# Default merge strategy with CI/CD
export TEA_MERGE_WAIT_CHECKS=true
```

## 🔧 Troubleshooting

### Common Issues and Solutions

#### Checks Not Appearing
```bash
# Check if commit has any statuses
tea pulls checks 123

# Verify commit SHA
tea pulls show 123 | grep -i commit

# Check repository webhook configuration
```

#### Timeouts During Wait
```bash
# Increase timeout
tea pulls wait 123 --timeout 3600

# Check individual failing checks
tea pulls checks 123 --state failure

# Monitor with verbose output
tea pulls wait 123 --verbose --interval 10
```

#### Trigger Not Working
```bash
# Force trigger even if checks running
tea pulls trigger 123 --force

# Verify repository has CI/CD configured
tea pulls status 123

# Check webhook logs in repository settings
```

### Debug Mode

Enable debug output for troubleshooting:

```bash
# Enable debug logging
export TEA_DEBUG=true

# Run commands with detailed output
tea pulls status 123 --verbose

# Check API calls and responses
tea pulls wait 123 --verbose 2>&1 | tee debug.log
```

## 📈 Performance and Limits

### API Usage Optimization

- **Intelligent Polling**: Adaptive polling intervals based on check status
- **Batch Operations**: Efficient handling of multiple check operations
- **Caching**: Status caching to reduce API calls during monitoring
- **Rate Limiting**: Automatic rate limit handling and backoff

### Resource Management

- **Memory Efficient**: Streaming processing for large check lists
- **Concurrent Safe**: Thread-safe operations for parallel monitoring
- **Timeout Handling**: Graceful timeout management with cleanup
- **Error Recovery**: Robust error handling with retry mechanisms

## 🔮 Future Enhancements

### Planned Features

1. **Pipeline Visualization**: ASCII art pipeline diagrams
2. **Log Streaming**: Real-time log streaming when API supports it
3. **Artifact Management**: Download and manage build artifacts
4. **Pipeline Analytics**: Historical pipeline performance analysis
5. **Custom Webhooks**: Integration with external notification systems

### API Dependencies

Some advanced features depend on future Gitea API enhancements:

- **Direct Log Access**: Requires Gitea Actions log API
- **Workflow Control**: Requires workflow run management API
- **Artifact Access**: Requires build artifact API
- **Pipeline Graphs**: Requires workflow structure API

---

This comprehensive CI/CD integration transforms tea CLI into a powerful DevOps tool, providing complete pipeline visibility and control for efficient development workflows.