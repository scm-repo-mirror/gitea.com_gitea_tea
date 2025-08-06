# Pull Request Management

Comprehensive pull request management with advanced features.

## Interactive Dashboard

Launch an interactive dashboard for real-time PR monitoring:

```bash
tea pulls dashboard                  # Launch dashboard
tea pulls dashboard --auto-refresh  # Enable auto-refresh
tea pulls dashboard --filter open   # Filter by state
```

**Features:**
- Real-time PR status updates
- Interactive filtering and sorting
- Bulk operations interface
- Auto-refresh monitoring

## Analytics and Reporting

Get insights into your team's PR performance:

```bash
tea pulls analytics                     # Show analytics overview
tea pulls analytics --format json      # Export as JSON
tea pulls analytics --time-range 30d   # Last 30 days
tea pulls analytics --team-only        # Team metrics only
```

**Metrics Available:**
- PR throughput and velocity
- Review time statistics
- Team performance indicators
- Quality metrics and trends

## Advanced PR Operations

### Bulk Operations
```bash
tea pulls bulk close --filter stale    # Close stale PRs
tea pulls bulk label --add urgent      # Add labels to multiple PRs
tea pulls bulk assign --reviewer alice # Assign reviewer to multiple PRs
```

### PR Status Monitoring
```bash
tea pulls status 123                   # Check PR status
tea pulls status 123 --watch           # Monitor status changes
tea pulls wait 123                     # Wait for checks to complete
```

### PR Synchronization
```bash
tea pulls sync 123                     # Sync with target branch
tea pulls sync 123 --strategy rebase   # Use specific strategy
tea pulls clean                        # Clean merged branches
```

## Templates and Automation

### PR Templates
```bash
tea pulls templates list               # List available templates
tea pulls create --template feature   # Create PR with template
tea pulls templates create feature    # Create new template
```

### Auto-merge
```bash
tea pulls automerge 123 --style squash     # Enable auto-merge
tea pulls automerge 123 --delete-branch    # Auto-delete branch
tea pulls no-automerge 123                 # Disable auto-merge
```

### Review Assignment
```bash
tea pulls assign-reviewers 123 --auto      # Smart reviewer assignment
tea pulls assign-reviewers 123 alice bob   # Assign specific reviewers
```

## CI/CD Integration

### Triggers and Retries
```bash
tea pulls trigger 123                  # Trigger CI/CD checks
tea pulls retry 123                    # Retry failed checks
tea pulls checks 123                   # Show check details
```

### Status Integration
```bash
tea pulls status 123 --verbose         # Detailed check status
tea pulls wait 123 --timeout 30m       # Wait with timeout
```

## Related Features

- [Merge Strategies](merge-strategies.md) - Advanced merge options
- [Dependencies](dependencies.md) - PR dependency management
- [Webhooks](webhooks.md) - Webhook integration
- [CI/CD Integration](cicd.md) - Actions and automation