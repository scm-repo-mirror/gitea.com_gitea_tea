# Getting Started with Tea

This guide will help you get started with tea, the official CLI for Gitea.

## Installation

### Package Managers
```bash
# macOS
brew install tea

# Arch Linux
pacman -S tea

# Alpine Linux
apk add tea

# Windows (MSYS2)
pacman -S mingw-w64-tea
```

### Binary Downloads
Download prebuilt binaries from [dl.gitea.com/tea/](https://dl.gitea.com/tea/)

### From Source
```bash
git clone https://gitea.com/gitea/tea.git
cd tea
make
make install
```

## Initial Setup

### Add Login
```bash
tea login add
# Follow prompts to add your Gitea instance
```

### Verify Setup
```bash
tea whoami
tea repos
```

## First Steps

### List Pull Requests
```bash
tea pulls                    # List open PRs
tea pulls --state all        # List all PRs
```

### Interactive Dashboard
```bash
tea pulls dashboard          # Launch interactive dashboard
```

### Create a Pull Request
```bash
tea pulls create --title "My Feature" --body "Description"
```

## Shell Completion

Enable shell completion for better experience:

```bash
# Bash
source <(tea completion bash)

# Zsh  
source <(tea completion zsh)

# Fish
tea completion fish > ~/.config/fish/completions/tea.fish
```

## Next Steps

- [Basic Commands](basic-commands.md) - Learn essential commands
- [Pull Request Management](../features/pull-requests.md) - Advanced PR features
- [Configuration](configuration.md) - Customize your setup