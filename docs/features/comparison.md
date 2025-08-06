# Git Forge CLI Comparison

[tea]: https://gitea.com/gitea/tea
[sip]: https://gitea.com/jolheiser/sip
[gitlab]: https://github.com/makkes/gitlab-cli
[glab]: https://github.com/profclems/glab
[gh]: https://cli.github.com

Last updated: 2025-01-08

## General Information

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Target forge | Gitea | Gitea | GitLab | GitLab | GitHub |
| Official support | ✓ | ✘ | ✘ | ✘ | ✓ |
| Development status | Active | Maintenance | Limited | Active | Active |
| Platform support | Cross-platform | Cross-platform | Cross-platform | Cross-platform | Cross-platform |

## Philosophy & Approach

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Aims to replace git CLI | ✘ | ✘ | ✘ | ✘ | ✓ |
| Decentralization focus | ✓ | ✓ | ✓ | ✓ | ✘ |
| Per-repo setup required | ✘ | ✘ | ✓ | ✘ | ✘ |
| Workflow helpers | ✓ | ✓ | ✓ | ✓ | ✓ |
| Interactive mode | ✓ | ✘ | ✘ | ✓ | ✓ |
| Programmatic output | ✓ | ✓ | ✓ | ✓ | ✓ |
| Machine-readable output | ✓ | ✓ | ✓ | ✓ | ✓ |
| XDG spec compliance | ✓ | ? | ? | ? | ? |

## Core Features

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Open web UI | ✓ | ✓ | ✓ | ✓ | ✓ |
| Repository management | ✓ | ✓ | ✓ | ✓ | ✓ |
| Issue management | ✓ | ✓ | ✓ | ✓ | ✓ |
| Pull/Merge request CRUD | ✓ | ✓ | ✓ | ✓ | ✓ |
| Milestone management | ✓ | ✓ | ✓ | ✓ | ✓ |
| Release management | ✓ | ✓ | ✓ | ✓ | ✓ |
| Label management | ✓ | ✓ | ✓ | ✓ | ✓ |
| Time tracking | ✓ | ✘ | ✘ | ✓ | ✘ |
| Organization management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Checkout PRs/MRs | ✓ | ✓ | ✓ | ✓ | ✓ |

## Advanced Pull Request Management

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Interactive dashboard | ✓ | ✘ | ✘ | ✘ | ✘ |
| Real-time monitoring | ✓ | ✘ | ✘ | ✘ | ✘ |
| PR analytics & metrics | ✓ | ✘ | ✘ | ✘ | [(✓)] |
| Smart merge strategies | ✓ | ✘ | ✘ | [(✓)] | [(✓)] |
| Batch operations | ✓ | ✘ | ✘ | [(✓)] | [(✓)] |
| PR dependencies | ✓ | ✘ | ✘ | ✘ | ✘ |
| Dependency graphs | ✓ | ✘ | ✘ | ✘ | ✘ |
| Auto-merge policies | ✓ | ✘ | ✘ | ✓ | ✓ |
| PR templates | ✓ | ✘ | ✓ | ✓ | ✓ |
| Review assignment | ✓ | ✘ | ✓ | ✓ | ✓ |

## Repository & Team Management

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Team management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Collaborator management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Permission management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Deploy key management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Repository settings | ✓ | ✘ | ✓ | ✓ | ✓ |
| Branch protection | [(✓)] | ✘ | ✓ | ✓ | ✓ |

## CI/CD & Automation

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Actions/CI management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Secrets management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Variables management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Webhook management | ✓ | ✘ | ✓ | ✓ | ✓ |
| Webhook templates | ✓ | ✘ | ✘ | ✘ | ✘ |
| Pipeline triggers | [(✓)] | ✘ | ✓ | ✓ | ✓ |
| Status checks | ✓ | ✘ | ✓ | ✓ | ✓ |

## Unique Features

### Tea-specific Features
- **Interactive PR Dashboard**: Real-time monitoring with auto-refresh
- **PR Dependency Management**: Complex dependency graphs and circular detection
- **Advanced Analytics**: Team performance metrics and insights
- **Smart Merge Strategies**: AI-driven merge decision making
- **Webhook Templates**: Pre-configured webhook setups
- **Comprehensive Bulk Operations**: Mass PR management capabilities

### GitHub CLI Features
- **GitHub-specific integrations**: Issues, discussions, projects
- **GitHub Actions**: Deep integration with workflows
- **GitHub Codespaces**: Development environment management

### GitLab CLI Features  
- **GitLab CI/CD**: Pipeline management and monitoring
- **GitLab-specific features**: Container registry, security scanning

## Performance & Usability

| Feature | [tea][tea] | [sip][sip] | [gitlab][gitlab] | [glab][glab] | [gh][gh] |
|---------|:----------:|:----------:|:----------------:|:------------:|:--------:|
| Startup speed | Fast | Fast | Fast | Fast | Fast |
| Memory usage | Low | Low | Low | Medium | Medium |
| Configuration complexity | Simple | Simple | Medium | Medium | Simple |
| Learning curve | Gentle | Gentle | Medium | Medium | Gentle |
| Documentation quality | Excellent | Good | Fair | Good | Excellent |

## Legend

- **✓**: Full support
- **(✓)**: Partial support or limited functionality
- **✘**: Not supported
- **?**: Unknown or unclear

## Summary

**Tea** stands out as the most comprehensive CLI for Gitea, offering unique features like PR dependency management, interactive dashboards, and advanced analytics that aren't available in other forge CLIs. While **gh** and **glab** provide excellent support for their respective platforms, tea's focus on Gitea-specific workflows and advanced PR management makes it the clear choice for Gitea users seeking powerful automation and workflow capabilities.
