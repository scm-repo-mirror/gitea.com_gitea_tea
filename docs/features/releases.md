# Release Management Workflow

The tea CLI now includes comprehensive release management capabilities that streamline the process of creating, managing, and automating releases with semantic versioning and changelog generation.

## Features

### 🚀 Automated Release Creation
- **Semantic Versioning**: Automatic version bumping (major, minor, patch, prerelease)
- **Changelog Generation**: Auto-generated changelogs from merged pull requests
- **Release Templates**: Customizable release note templates
- **Release Branches**: Optional automated release branch creation

### 📝 Changelog Management
- **Smart Categorization**: Automatically categorize PRs by type (features, bugs, docs, etc.)
- **Flexible Formats**: Support for markdown, JSON, and plain text output
- **Custom Categories**: Configure custom changelog categories and PR labels
- **PR Integration**: Include pull request information and author credits

### 🔧 Version Management
- **File Updates**: Automatically update version numbers in project files
- **Multiple Formats**: Support for package.json, pyproject.toml, Cargo.toml, go.mod, and more
- **Dry Run Mode**: Preview changes before applying them
- **Git Integration**: Seamless integration with git tags and branches

### 📊 Release Status
- **Status Dashboard**: View current release information and next version suggestions
- **Release History**: Track release timeline and patterns
- **Version Analysis**: Intelligent next version prediction

## Usage Examples

### Create a New Release

```bash
# Create a patch release with auto-generated changelog
tea releases workflow create --type patch --auto-changelog

# Create a minor release with custom version
tea releases workflow create v2.1.0 --create-branch --template release-template.md

# Create a prerelease
tea releases workflow create --type prerelease --prerelease --draft
```

### Generate Changelog

```bash
# Generate changelog since last release
tea releases workflow changelog

# Generate changelog between specific tags
tea releases workflow changelog v1.0.0 v1.1.0 --group-by-type

# Save changelog to file
tea releases workflow changelog --output CHANGELOG.md --format markdown
```

### Bump Version

```bash
# Bump patch version in project files
tea releases workflow bump patch

# Bump minor version with custom files
tea releases workflow bump minor --file package.json --file pyproject.toml

# Dry run to preview changes
tea releases workflow bump major --dry-run
```

### Check Release Status

```bash
# View current release status and next version suggestions
tea releases workflow status
```

## Configuration

### Release Template

Create a release template file (e.g., `release-template.md`):

```markdown
# Release {{.Version}}

Released on {{.Date}}

## What's Changed

{{.Changelog}}

## Installation

Download the latest version from the [releases page](https://github.com/owner/repo/releases/tag/{{.Version}}).

## Thanks

Thanks to all contributors who made this release possible!
```

### Changelog Configuration

The workflow supports automatic categorization of pull requests:

- **🚀 Features**: PRs with titles containing "feat" or "feature", or labeled with "enhancement"
- **🐛 Bug Fixes**: PRs with titles containing "fix" or "bug", or labeled with "bug"
- **📚 Documentation**: PRs with titles containing "doc" or labeled with "documentation"
- **🔧 Other**: All other changes

## Command Reference

### `tea releases workflow create [version]`

Create a new release with automated workflow features.

**Options:**
- `--version`: Specify release version (e.g., v1.2.3, 2.0.0-rc1)
- `--type`: Release type (major, minor, patch, prerelease)
- `--base-branch`: Base branch for release (default: main)
- `--auto-changelog`: Generate changelog automatically (default: true)
- `--changelog-since`: Generate changelog since this tag/commit
- `--draft`: Create as draft release
- `--prerelease`: Mark as pre-release
- `--template`: Release notes template file
- `--create-branch`: Create release branch
- `--dry-run`: Show what would be done without executing

### `tea releases workflow status`

Display current release status and next version suggestions.

### `tea releases workflow changelog [from-tag] [to-tag]`

Generate changelog from pull requests and commits.

**Options:**
- `--since`: Generate changelog since this tag/commit
- `--until`: Generate changelog until this tag/commit (default: HEAD)
- `--format`: Output format (markdown, json, plain)
- `--output`: Output file (default: stdout)
- `--group-by-type`: Group changes by type (default: true)
- `--include-prs`: Include pull request information (default: true)

### `tea releases workflow bump [bump-type]`

Bump version numbers in project files.

**Options:**
- `--type`: Bump type (major, minor, patch, prerelease)
- `--file`: Files to update version in (supports glob patterns)
- `--dry-run`: Show what would be changed without executing
- `--commit-message`: Commit message template (default: "chore: bump version to {{.Version}}")

## Semantic Versioning

The workflow follows [Semantic Versioning](https://semver.org/) principles:

- **Major**: Breaking changes (1.0.0 → 2.0.0)
- **Minor**: New features, backward compatible (1.0.0 → 1.1.0)
- **Patch**: Bug fixes, backward compatible (1.0.0 → 1.0.1)
- **Prerelease**: Pre-release versions (1.0.0 → 1.0.1-rc1)

## Integration with Existing Workflow

The release workflow integrates seamlessly with existing tea CLI release commands:

```bash
# List all releases
tea releases list

# Create a basic release (existing command)
tea releases create v1.0.0

# Use the enhanced workflow (new)
tea releases workflow create v1.0.0 --auto-changelog --create-branch
```

## Best Practices

### 1. **Use Conventional Commits**
Structure your commit messages for better changelog generation:
```
feat: add user authentication
fix: resolve login timeout issue
docs: update API documentation
```

### 2. **Label Your PRs**
Use descriptive labels for better categorization:
- `enhancement` / `feature` for new features
- `bug` / `bugfix` for bug fixes
- `documentation` / `docs` for documentation changes

### 3. **Release Branches**
For major releases, consider using release branches:
```bash
tea releases workflow create v2.0.0 --create-branch --base-branch develop
```

### 4. **Prerelease Testing**
Use prereleases for testing before official releases:
```bash
tea releases workflow create --type prerelease --prerelease --draft
```

### 5. **Version File Management**
Keep version numbers synchronized across project files:
```bash
tea releases workflow bump patch --file package.json --file pyproject.toml
```

## Examples

### Complete Release Workflow

```bash
# 1. Check current status
tea releases workflow status

# 2. Create changelog to review changes
tea releases workflow changelog --output CHANGELOG-draft.md

# 3. Bump version in project files
tea releases workflow bump minor --file package.json

# 4. Create the release with workflow automation
tea releases workflow create v1.2.0 --auto-changelog --create-branch --template release-template.md

# 5. Verify the release
tea releases list
```

### Hotfix Release

```bash
# Create hotfix branch and release
tea releases workflow create v1.1.1 --type patch --base-branch main --auto-changelog
```

### Beta Release

```bash
# Create beta prerelease
tea releases workflow create v2.0.0-beta1 --prerelease --draft --auto-changelog
```

This enhanced release management system provides a complete solution for managing releases, from version bumping to changelog generation, making the release process more consistent, automated, and professional.