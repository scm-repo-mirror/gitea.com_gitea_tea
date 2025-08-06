# Tea Documentation

Tea is the official command-line interface for Gitea, providing comprehensive repository management capabilities.

## Quick Navigation

### User Guide
- [Getting Started](user-guide/getting-started.md) - Installation and basic setup
- [Basic Commands](user-guide/basic-commands.md) - Essential tea commands
- [Configuration](user-guide/configuration.md) - Setting up tea for your workflow

### Features
- [Pull Request Management](features/pull-requests.md) - Complete PR workflow management
- [Repository Management](features/repositories.md) - Teams, collaborators, and settings
- [CI/CD Integration](features/cicd.md) - Actions, webhooks, and automation
- [Advanced Features](features/advanced.md) - Merge strategies, dependencies, analytics
- [Feature Comparison](features/comparison.md) - Compare with other git forge CLIs

### Development
- [Contributing](development/contributing.md) - How to contribute to tea
- [Architecture](development/architecture.md) - Understanding tea's structure
- [Testing](development/testing.md) - Running and writing tests

### Examples
- [Workflow Examples](examples/workflows.md) - Common workflow patterns
- [CI/CD Examples](examples/cicd.md) - Integration examples
- [Automation Scripts](examples/automation.md) - Automation examples

## Features Overview

Tea provides advanced functionality including:

- **Interactive Dashboard**: Real-time PR monitoring
- **Smart Merge Strategies**: AI-driven merge decisions
- **Dependency Management**: PR dependency tracking
- **Webhook Integration**: Complete webhook management
- **Team Management**: Comprehensive team workflows
- **Analytics**: Performance and team metrics
- **Automation**: CI/CD integration and scripting

## Quick Examples

```bash
# Launch interactive dashboard
tea pulls dashboard

# Smart merge with best strategy
tea pulls merge-strategies smart 123

# Create PR with dependency
tea pulls depends add 123 456

# Set up CI/CD webhook
tea pulls webhooks create --template ci-cd
```

For more examples and detailed usage, see the [User Guide](user-guide/getting-started.md).