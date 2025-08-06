# Pull Request Webhook Integration

The tea CLI provides comprehensive webhook integration for pull request workflows, allowing you to easily set up, manage, and monitor webhooks specifically designed for PR events.

## Overview

The `tea pulls webhooks` command suite provides:
- **Smart PR Event Detection**: Automatically identifies and filters webhooks configured for pull request events
- **Template-based Setup**: Predefined templates for common webhook scenarios
- **Comprehensive Management**: Full CRUD operations for PR-specific webhooks
- **Event Validation**: Ensures webhooks are properly configured for PR workflows

## Commands

### List PR Webhooks

```bash
tea pulls webhooks list
```

Lists all webhooks that are configured to handle pull request events. This filters out webhooks that only handle non-PR events like push, issues, etc.

### Create PR Webhook

```bash
tea pulls webhooks create <webhook-url> [options]
```

Creates a new webhook optimized for pull request events.

#### Basic Usage

```bash
# Create a basic PR webhook
tea pulls webhooks create https://api.example.com/webhook

# Create with custom events
tea pulls webhooks create https://api.example.com/webhook --events "pull_request,pull_request_review_approved"

# Create with authentication
tea pulls webhooks create https://api.example.com/webhook --secret "my-secret-key"
```

#### Using Templates

Templates provide predefined event configurations for common use cases:

```bash
# CI/CD integration (minimal events for automated testing)
tea pulls webhooks create https://ci.example.com/webhook --template ci-cd

# Full notification system (comprehensive PR events)
tea pulls webhooks create https://notify.example.com/webhook --template notification

# Complete integration (all PR-related events)
tea pulls webhooks create https://integration.example.com/webhook --template integration
```

#### Template Details

| Template | Events Included | Use Case |
|----------|----------------|----------|
| `ci-cd` | pull_request, pull_request_sync, pull_request_review_approved | Automated testing and CI/CD triggers |
| `notification` | pull_request, pull_request_comment, pull_request_review_*, pull_request_assigned | Comprehensive notification systems |
| `integration` | All PR events | Full integration with external systems |
| `minimal` | pull_request | Basic PR open/close notifications |

#### Advanced Options

```bash
# Discord webhook with branch filtering
tea pulls webhooks create https://discord.com/api/webhooks/xxx --type discord --branch-filter "main,develop"

# Slack webhook with custom authorization
tea pulls webhooks create https://hooks.slack.com/services/xxx --type slack --authorization-header "Bearer token123"

# Custom content type for specific integrations
tea pulls webhooks create https://api.example.com/webhook --content-type form
```

### Update PR Webhook

```bash
tea pulls webhooks update <webhook-id> [options]
```

Updates an existing webhook configuration.

```bash
# Update webhook URL
tea pulls webhooks update 123 --url https://new-api.example.com/webhook

# Add more events
tea pulls webhooks update 123 --events "pull_request,pull_request_comment,pull_request_sync"

# Disable webhook
tea pulls webhooks update 123 --inactive

# Update secret
tea pulls webhooks update 123 --secret "new-secret-key"
```

### Delete PR Webhook

```bash
tea pulls webhooks delete <webhook-id>
```

Deletes a webhook. Includes safety check to confirm if the webhook is configured for PR events.

```bash
# Delete webhook with confirmation
tea pulls webhooks delete 123
```

### Test PR Webhook

```bash
tea pulls webhooks test <webhook-id> [options]
```

Validates webhook configuration and provides testing guidance.

```bash
# Test webhook configuration
tea pulls webhooks test 123

# Specify event type for testing context
tea pulls webhooks test 123 --event pull_request_review_approved
```

## Event Types

The webhook integration recognizes these pull request events:

### Core Events
- `pull_request` - PR opened, closed, reopened, edited
- `pull_request_sync` - PR synchronized (new commits pushed)

### Review Events
- `pull_request_review_approved` - PR approved by reviewer
- `pull_request_review_rejected` - Changes requested by reviewer
- `pull_request_comment` - Comments on PR

### Management Events
- `pull_request_assigned` - PR assigned to user
- `pull_request_label` - Labels added/removed from PR
- `pull_request_milestone` - Milestone added/removed from PR

## Supported Webhook Types

| Type | Description | Common Use Cases |
|------|-------------|------------------|
| `gitea` | Gitea-native webhook format | Custom integrations, CI/CD |
| `slack` | Slack-compatible format | Team notifications |
| `discord` | Discord webhook format | Community notifications |
| `dingtalk` | DingTalk integration | Enterprise messaging |
| `telegram` | Telegram bot integration | Personal/team notifications |
| `msteams` | Microsoft Teams integration | Corporate environments |
| `feishu` | Feishu (Lark) integration | Asian markets |

## Integration Patterns

### CI/CD Integration

```bash
# Set up webhook for automated testing
tea pulls webhooks create https://ci.mycompany.com/gitea-webhook \
  --template ci-cd \
  --branch-filter "main,develop,release/*" \
  --secret "${CI_WEBHOOK_SECRET}"
```

### Notification Systems

```bash
# Slack notifications for team
tea pulls webhooks create https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXXXXXX \
  --type slack \
  --template notification

# Discord notifications for community
tea pulls webhooks create https://discord.com/api/webhooks/123456789/abcdefgh \
  --type discord \
  --events "pull_request,pull_request_review_approved"
```

### External Tool Integration

```bash
# Full integration for project management tools
tea pulls webhooks create https://api.projecttool.com/webhooks/gitea \
  --template integration \
  --authorization-header "X-API-Key: ${PROJECT_API_KEY}" \
  --content-type json
```

## Security Best Practices

1. **Use Secrets**: Always configure webhook secrets for authentication
   ```bash
   tea pulls webhooks create https://api.example.com/webhook --secret "$(openssl rand -hex 32)"
   ```

2. **Branch Filtering**: Limit webhooks to specific branches when appropriate
   ```bash
   tea pulls webhooks create https://api.example.com/webhook --branch-filter "main,develop"
   ```

3. **Authorization Headers**: Use proper authentication headers for external services
   ```bash
   tea pulls webhooks create https://api.example.com/webhook --authorization-header "Bearer ${API_TOKEN}"
   ```

4. **Regular Testing**: Periodically test webhook configurations
   ```bash
   tea pulls webhooks test 123
   ```

## Troubleshooting

### Webhook Not Triggering

1. **Check Event Configuration**: Ensure the webhook includes the required events
   ```bash
   tea pulls webhooks test 123  # Shows current configuration
   ```

2. **Verify URL**: Test the webhook endpoint manually

3. **Check Branch Filter**: Ensure the PR branch matches any configured filters

4. **Review Logs**: Check Gitea's webhook delivery logs in the repository settings

### Common Issues

| Issue | Solution |
|-------|----------|
| Webhook shows as "not PR-related" | Add PR events: `--events "pull_request"` |
| 404 errors on webhook URL | Verify the endpoint URL is correct |
| Authentication failures | Check secret and authorization headers |
| Events not triggering | Ensure event types match expected PR actions |

## Migration from General Webhooks

If you have existing general webhooks that you want to convert for PR-specific use:

```bash
# List all webhooks to find the ID
tea webhooks list

# Update to focus on PR events
tea pulls webhooks update <webhook-id> --events "pull_request,pull_request_review_approved"

# Test the updated configuration
tea pulls webhooks test <webhook-id>
```

## Examples

### Complete CI/CD Setup

```bash
#!/bin/bash
# Set up complete CI/CD webhook integration

WEBHOOK_URL="https://ci.mycompany.com/gitea"
WEBHOOK_SECRET=$(openssl rand -hex 32)

# Create CI/CD webhook
tea pulls webhooks create "${WEBHOOK_URL}" \
  --template ci-cd \
  --secret "${WEBHOOK_SECRET}" \
  --branch-filter "main,develop,feature/*" \
  --authorization-header "X-CI-Token: ${CI_API_TOKEN}"

echo "Webhook created successfully!"
echo "Secret: ${WEBHOOK_SECRET}"
```

### Multi-Channel Notifications

```bash
#!/bin/bash
# Set up notifications for multiple channels

# Slack for development team
tea pulls webhooks create "${SLACK_DEV_WEBHOOK}" \
  --type slack \
  --template notification \
  --events "pull_request,pull_request_review_approved,pull_request_review_rejected"

# Discord for community
tea pulls webhooks create "${DISCORD_WEBHOOK}" \
  --type discord \
  --events "pull_request" \
  --branch-filter "main"

# Email notifications via custom service
tea pulls webhooks create "${EMAIL_SERVICE_WEBHOOK}" \
  --template minimal \
  --secret "${EMAIL_SERVICE_SECRET}"
```

This webhook integration provides a powerful and flexible way to connect your PR workflow with external systems, ensuring that all stakeholders stay informed and automated processes trigger correctly.