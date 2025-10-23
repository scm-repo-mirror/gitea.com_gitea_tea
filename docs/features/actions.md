# Gitea Actions CLI

The `tea actions` commands allow you to manage Gitea Actions workflows, secrets, variables, and runs directly from the command line.

## Managing Workflow Runs

### List Workflow Runs

```bash
# List recent workflow runs
tea actions runs list

# Filter by branch
tea actions runs list --branch main

# Filter by status
tea actions runs list --status success

# Limit results
tea actions runs list --limit 20
```

### View Workflow Run Details

```bash
# Show detailed information about a specific run
tea actions runs show 123
```

### View Workflow Logs

```bash
# Show logs for a specific workflow run
tea actions runs logs 123

# Show logs for a specific job within the run
tea actions runs logs 123 --job test

# Follow logs in real-time (when implemented)
tea actions runs logs 123 --follow
```

## Managing Secrets

```bash
# List secrets
tea actions secrets list

# Create a secret
tea actions secrets create MY_SECRET "secret_value"

# Create a secret from file
tea actions secrets create MY_SECRET --file secret.txt

# Create a secret from stdin
echo "secret_value" | tea actions secrets create MY_SECRET --stdin

# Delete a secret
tea actions secrets delete MY_SECRET
```

## Managing Variables

```bash
# List variables
tea actions variables list

# Set a variable
tea actions variables set MY_VAR "variable_value"

# Set a variable from file
tea actions variables set MY_VAR --file var.txt

# Set a variable from stdin
echo "variable_value" | tea actions variables set MY_VAR --stdin

# Delete a variable
tea actions variables delete MY_VAR
```

## Examples

### Debugging Failed Workflows

```bash
# Find failed runs
tea actions runs list --status failure

# Get details and logs for debugging
tea actions runs show 456
tea actions runs logs 456
```

### CI/CD Pipeline Integration

You can use these commands in scripts to automate CI/CD workflows or create dashboards for monitoring workflow status.