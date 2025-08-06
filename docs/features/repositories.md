# Repository Management

Comprehensive repository administration and collaboration features.

## Repository Settings

### Basic Settings
```bash
tea repos settings                      # View current settings
tea repos settings --description "New description"
tea repos settings --private           # Make repository private
tea repos settings --default-branch main
```

### Advanced Configuration
```bash
tea repos settings --allow-merge-commits false
tea repos settings --allow-squash-merge true
tea repos settings --allow-rebase-merge true
tea repos settings --delete-branch-after-merge true
```

## Collaborators

### Managing Collaborators
```bash
tea collaborators list                  # List all collaborators
tea collaborators add alice --permission write
tea collaborators remove bob
tea collaborators permission alice admin
```

### Permission Levels
- **read**: Read-only access
- **write**: Read and write access
- **admin**: Full administrative access

## Teams

Teams provide a way to manage groups of users across repositories.

### Team Management
```bash
tea teams list                          # List organization teams
tea teams create developers --description "Development team"
tea teams delete old-team
tea teams edit developers --description "Updated description"
```

### Team Members
```bash
tea teams members developers            # List team members
tea teams add-member developers alice
tea teams remove-member developers bob
```

### Team Repository Access
```bash
tea teams repos developers              # List team repositories
tea teams add-repo developers myrepo --permission write
tea teams remove-repo developers oldrepo
```

## Deploy Keys

Secure deployment access through SSH keys.

### Managing Deploy Keys
```bash
tea deploykeys list                     # List all deploy keys
tea deploykeys add "CI Key" --key ~/.ssh/id_rsa.pub
tea deploykeys add "Deploy Key" --key-file deploy.pub --read-only
tea deploykeys remove "Old Key"
```

### Key Options
- **--read-only**: Key can only read repository (default)
- **--read-write**: Key can read and write to repository

## Webhooks

Repository-level webhook management.

### Basic Webhook Operations
```bash
tea webhooks list                       # List all webhooks
tea webhooks create --url https://example.com/webhook
tea webhooks update 123 --events push,pull_request
tea webhooks delete 123
```

### Event Types
- **push**: Code push events
- **pull_request**: PR creation and updates
- **issues**: Issue events
- **create**: Branch/tag creation
- **delete**: Branch/tag deletion
- **release**: Release events

## Actions Integration

GitHub Actions-compatible secrets and variables.

### Secrets Management
```bash
tea actions secrets list               # List secrets
tea actions secrets create API_KEY "secret-value"
tea actions secrets delete OLD_SECRET
```

### Variables Management
```bash
tea actions variables list             # List variables
tea actions variables set ENV_VAR "production"
tea actions variables delete OLD_VAR
```

## Repository Statistics

### Basic Information
```bash
tea repos                              # List repositories
tea repos show                         # Show detailed info
tea repos show --with-stats            # Include statistics
```

### Advanced Queries
```bash
tea repos --organization myorg         # Organization repositories
tea repos --user alice                 # User repositories
tea repos --archived                   # Include archived repos
```

## Best Practices

### Security
1. Use deploy keys for automated deployments
2. Limit collaborator permissions to minimum required
3. Regularly audit team memberships
4. Use webhooks for secure integrations

### Team Management
1. Organize users into logical teams
2. Use team-based repository access
3. Document team purposes and responsibilities
4. Regular access reviews

### Automation
1. Set up webhooks for CI/CD integration
2. Use Actions secrets for sensitive data
3. Configure auto-merge policies
4. Implement branch protection rules

## Related Features

- [Pull Request Management](pull-requests.md) - Advanced PR workflows
- [CI/CD Integration](cicd.md) - Actions and automation
- [Webhooks](webhooks.md) - Detailed webhook configuration