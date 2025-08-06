# Basic Commands

Essential tea commands for daily use.

## Repository Operations

### List Repositories
```bash
tea repos                    # List your repositories
tea repos --organization myorg  # List organization repos
```

### Repository Information
```bash
tea repos show               # Show current repo details
tea repos settings           # View repository settings
```

## Issues

### List Issues
```bash
tea issues                   # List open issues
tea issues --state all       # List all issues
tea issues --milestone v1.0  # Filter by milestone
```

### Create Issues
```bash
tea issues create --title "Bug report" --body "Description"
```

### Manage Issues
```bash
tea issues close 123         # Close issue
tea issues reopen 123        # Reopen issue
tea comment create 123 "Comment text"  # Add comment
```

## Pull Requests

### Basic PR Operations
```bash
tea pulls                    # List open PRs
tea pulls 123                # Show PR details
tea pulls create             # Create new PR
tea pulls checkout 123       # Checkout PR locally
```

### PR Actions
```bash
tea pulls merge 123          # Merge PR
tea pulls close 123          # Close PR
tea pulls approve 123        # Approve PR
tea pulls review 123         # Add review
```

## Labels and Milestones

### Labels
```bash
tea labels                   # List labels
tea labels create "bug" --color red --description "Bug reports"
```

### Milestones
```bash
tea milestones               # List milestones
tea milestones create "v1.0" --due-date 2024-12-31
```

## Organizations and Teams

### Organizations
```bash
tea organizations            # List organizations
tea organizations create myorg --description "My Organization"
```

### Teams
```bash
tea teams list               # List teams in organization
tea teams create dev-team --description "Developers"
tea teams add-member dev-team alice
```

## Helpers

### Open in Browser
```bash
tea open                     # Open repo in browser
tea open issues              # Open issues page
tea open 123                 # Open specific issue/PR
```

### Clone Repository
```bash
tea clone owner/repo         # Clone repository
tea clone owner/repo --depth 1  # Shallow clone
```

## Global Options

Most commands support these global options:

```bash
--repo owner/repo            # Specify repository
--remote upstream            # Use specific git remote
--login instance.com         # Use specific login
--output json                # JSON output format
--quiet                      # Suppress output
```

## Next Steps

- [Configuration](configuration.md) - Customize tea settings
- [Pull Request Management](../features/pull-requests.md) - Advanced PR features