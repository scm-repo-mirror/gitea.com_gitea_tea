# <img alt='tea logo' src='https://gitea.com/repo-avatars/550-80a3a8c2ab0e2c2d69f296b7f8582485' height="40"/> *T E A*

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Release](https://raster.shields.io/badge/dynamic/json.svg?label=release&url=https://gitea.com/api/v1/repos/gitea/tea/releases&query=$[0].tag_name)](https://gitea.com/gitea/tea/releases)
[![Join the chat at https://img.shields.io/discord/322538954119184384.svg](https://img.shields.io/discord/322538954119184384.svg)](https://discord.gg/Gitea)
[![Go Report Card](https://goreportcard.com/badge/code.gitea.io/tea)](https://goreportcard.com/report/code.gitea.io/tea) [![GoDoc](https://pkg.go.dev/badge/code.gitea.io/tea?status.svg)](https://godoc.org/code.gitea.io/tea)
![Tea Release Status](https://gitea.com/gitea/tea/actions/workflows/release-nightly.yml/badge.svg)

## The official CLI for Gitea

![demo gif](./demo.gif)

```
   tea - command line tool to interact with Gitea
   version 0.8.0-preview

 USAGE
   tea command [subcommand] [command options] [arguments...]

 DESCRIPTION
   tea is a productivity helper for Gitea. It can be used to manage most entities on
   one or multiple Gitea instances & provides local helpers like 'tea pr checkout'.
   
   tea tries to make use of context provided by the repository in $PWD if available.
   tea works best in a upstream/fork workflow, when the local main branch tracks the
   upstream repo. tea assumes that local git state is published on the remote before
   doing operations with tea.    Configuration is persisted in $XDG_CONFIG_HOME/tea.

 COMMANDS
   help, h  Shows a list of commands or help for one command
   ENTITIES:
     issues, issue, i                    List, create and update issues
     pulls, pull, pr                     Manage and checkout pull requests
     labels, label                       Manage issue labels
     milestones, milestone, ms           List and create milestones
     releases, release, r                Manage releases
     release assets, release asset, r a  Manage release attachments
     times, time, t                      Operate on tracked times of a repository's issues & pulls
     organizations, organization, org    List, create, delete organizations
     repos, repo                         Show repository details
     comment, c                          Add a comment to an issue / pr
     teams, team                         Manage organization teams
     collaborators, collaborator         Manage repository collaborators
     webhooks, webhook                   Manage repository webhooks
     actions, action                     Manage Actions secrets and variables
     deploykeys, deploykey              Manage repository deploy keys
   HELPERS:
     open, o                         Open something of the repository in web browser
     notifications, notification, n  Show notifications
     clone, C                        Clone a repository locally
   SETUP:
     logins, login                  Log in to a Gitea server
     logout                         Log out from a Gitea server
     whoami                         Show current logged in user

 OPTIONS
   --help, -h     show help (default: false)
   --version, -v  print the version (default: false)

 EXAMPLES
   tea login add                       # add a login once to get started

   tea pulls                           # list open pulls for the repo in $PWD
   tea pulls dashboard                 # launch interactive PR dashboard
   tea pulls analytics --time-range 7d # show PR analytics for last week
   tea pulls --repo $HOME/foo          # list open pulls for the repo in $HOME/foo
   tea pulls --remote upstream         # list open pulls for the repo pointed at by
                                       # your local "upstream" git remote
   # list open pulls for any gitea repo at the given login instance
   tea pulls --repo gitea/tea --login gitea.com

   tea pulls merge-strategies smart 123       # smart merge PR 123
   tea pulls depends add 123 456              # PR 123 depends on PR 456
   tea pulls webhooks create --template ci-cd # create CI/CD webhook
   tea pulls bulk close --filter stale       # close stale PRs

   tea milestone issues 0.7.0          # view open issues for milestone '0.7.0'
   tea issue 189                       # view contents of issue 189
   tea open 189                        # open web ui for issue 189
   tea open milestones                 # open web ui for milestones

   tea teams create developers         # create a development team
   tea actions secrets create API_KEY "value" # create Actions secret
   tea actions variables set API_URL https://api.example.com  # set Actions variable

   # send gitea desktop notifications every 5 minutes (bash + libnotify)
   while :; do tea notifications --mine -o simple | xargs -i notify-send {}; sleep 300; done

 ABOUT
   Written & maintained by The Gitea Authors.
   If you find a bug or want to contribute, we'll welcome you at https://gitea.com/gitea/tea.
   More info about Gitea itself on https://about.gitea.com.
```

- [Compare features with other git forge CLIs](./docs/features/comparison.md)
- tea uses [code.gitea.io/sdk](https://code.gitea.io/sdk) and interacts with the Gitea API.

## Advanced Pull Request Management

Tea now includes comprehensive pull request management features:

### Interactive Dashboard
```bash
tea pulls dashboard                     # Launch interactive PR dashboard
tea pulls dashboard --auto-refresh     # Enable auto-refresh monitoring
tea pulls dashboard --filter open      # Filter by PR state
```

### Analytics & Reporting
```bash
tea pulls analytics                     # Show PR analytics and team metrics
tea pulls analytics --format json      # Export analytics as JSON
tea pulls analytics --time-range 30d   # Analyze last 30 days
```

### Advanced Merge Strategies
```bash
tea pulls merge-strategies smart 123   # Smart merge based on PR characteristics
tea pulls merge-strategies batch --all-ready  # Batch merge ready PRs
tea pulls merge-strategies policy apply 123 --policy strict  # Apply merge policies
```

### Dependency Management
```bash
tea pulls depends add 123 456          # PR 123 depends on PR 456
tea pulls depends list                 # Show all dependencies
tea pulls depends graph --format dot   # Visualize dependency graph
```

### Webhook Integration
```bash
tea pulls webhooks create --template ci-cd  # Create CI/CD webhook
tea pulls webhooks list                     # List PR-specific webhooks
tea pulls webhooks test 123                 # Test webhook configuration
```

### Auto-merge & Templates
```bash
tea pulls automerge 123 --style squash     # Enable auto-merge
tea pulls templates list                   # Show available PR templates
tea pulls create --template feature       # Create PR with template
```

### Enhanced PR Operations
```bash
tea pulls status 123 --watch             # Monitor PR check status
tea pulls sync --strategy rebase          # Sync PR with target branch
tea pulls bulk close --filter stale      # Bulk operations on multiple PRs
```

## Repository Management

### Team Management
```bash
tea teams create developers --description "Development team"
tea teams add-member developers alice      # Add team member
tea teams add-repo developers myrepo       # Grant team access to repo
```

### Collaborator Management
```bash
tea collaborators add alice --permission write  # Add collaborator
tea collaborators list --format table          # List all collaborators
tea collaborators permission alice read        # Change permissions
```

### Deploy Keys
```bash
tea deploykeys add "CI Key" --key ~/.ssh/id_rsa.pub  # Add deploy key
tea deploykeys list                                  # List all keys
tea deploykeys remove "CI Key"                       # Remove key
```

### Actions & CI/CD
```bash
tea actions secrets create API_KEY "secret-value"  # Create secret
tea actions variables set ENV_VAR "production"     # Set variable
tea actions secrets list                           # List all secrets
```

### Webhook Management
```bash
tea webhooks create --url https://example.com/hook --events push,pull_request
tea webhooks list --format json                    # Export webhook config
tea webhooks update 123 --events push              # Update webhook events
```

## Documentation

Comprehensive documentation is available in the [docs/](./docs/) folder:

### User Guide
- [Getting Started](./docs/user-guide/getting-started.md) - Installation and basic setup
- [Basic Commands](./docs/user-guide/basic-commands.md) - Essential tea commands
- [Configuration](./docs/user-guide/configuration.md) - Setting up tea for your workflow

### Features
- [Pull Request Management](./docs/features/pull-requests.md) - Complete PR workflow management
- [Advanced Merge Strategies](./docs/features/merge-strategies.md) - Smart merging and policies
- [Repository Management](./docs/features/repositories.md) - Teams, collaborators, and settings
- [Webhook Integration](./docs/features/webhooks.md) - Complete webhook setup guide
- [CI/CD Integration](./docs/features/cicd.md) - Actions, secrets, and automation
- [Dependency Management](./docs/features/dependencies.md) - PR dependency workflows

### Examples
- [Workflow Examples](./docs/examples/workflows.md) - Common workflow patterns
- [CI/CD Examples](./docs/examples/cicd.md) - Integration examples
- [Automation Scripts](./docs/examples/automation.md) - Automation examples

### Getting Started with Advanced Features

1. **Enable PR Dashboard**: `tea pulls dashboard` for real-time monitoring
2. **Set up Analytics**: `tea pulls analytics` to track team performance
3. **Configure Auto-merge**: `tea pulls automerge --help` for automated merging
4. **Create Webhooks**: `tea pulls webhooks create --template ci-cd` for CI integration
5. **Manage Dependencies**: `tea pulls depends --help` for complex PR workflows

For complete documentation, visit the [Documentation Index](./docs/index.md).

## Installation

There are different ways to get `tea`:

1. Install via your system package manager:
    - macOS via `brew` (official):
      ```sh
      brew install tea
      ```
    - arch linux ([tea](https://archlinux.org/packages/extra/x86_64/tea/), thirdparty)
    - alpine linux ([tea](https://pkgs.alpinelinux.org/packages?name=tea&branch=edge), thirdparty)
    - Windows via `MSYS2` ([tea](https://packages.msys2.org/base/mingw-w64-tea), thirdparty)

2. Use the prebuilt binaries from [dl.gitea.com](https://dl.gitea.com/tea/)

3. Install from source: [see *Compilation*](#compilation)

4. Docker (thirdparty): [tgerczei/tea](https://hub.docker.com/r/tgerczei/tea)

5. asdf (thirdparty): [mvaldes14/asdf-tea](https://github.com/mvaldes14/asdf-tea)

### Log in to Gitea from tea

Gitea can use many different authentication schemes, and not every authentication method will work with every Gitea deployment. When you are a Gitea instance administrator you can tweak your settings to fit your use case. For the method that is most likely to work with any Gitea deployment use the following steps:

1. Open your Gitea instance in a web browser

2. Log in to Gitea in your web browser. Any MFA, IDP, or whatever else should be available this way.

3. In your "user settings", generate an application token with at least **user read** permissions. If you want to do anything useful with the token add additional permissions/scopes.

4. Run `tea login add`, select **application token** authentication when asked for authentication type, and answer **yes** to the question if you have a token. Paste the generated token when asked for one.

You should now be logged in to your gitea instance from tea.

Since 0.10 Gitea supports the much simpler oauth workflow but oauth may not be available on all Gitea deployments, and gets much more complex when running tea on a remote system.

### Shell completion

If you installed from source or the package does not provide the completions with it you can add them yourself with `tea completion <shell>` command which is not visible in help. To generate the completions run one of the following commands depending on your shell.

```shell
# .bashrc
source <(tea completion bash)

# .zshrc
source <(tea completion zsh)

# fish
tea completion fish > ~/.config/fish/completions/tea.fish

# Powershell
Output the script to path/to/autocomplete/tea.ps1 an run it.
```

## Compilation

Make sure you have a current go version installed (1.23 or newer).

- To compile the source yourself with the recommended flags & tags:
  ```sh
  git clone https://gitea.com/gitea/tea.git # or: tea clone gitea.com/gitea/tea ;)
  cd tea
  make
  ```
  Note that GNU Make (gmake on OpenBSD) is required.
  If you want to install the compiled program you have to execute the following command:
  ```sh
  make install
  ```
  This installs the binary into the "bin" folder inside of your GOPATH folder (`go env GOPATH`). It is possible that this folder isn't in your PATH Environment Variable. 

- For a quick installation without `git` & `make`, set $version and exec:
  ```sh
  go install code.gitea.io/tea@${version}
  ```

## Contributing

Fork -> Patch -> Push -> Pull Request

- `make test` run testsuite
- `make vet`  run checks (check the order of imports; preventing failure on CI pipeline beforehand)
- ... (for other development tasks, check the `Makefile`)

**Please** read the [CONTRIBUTING](CONTRIBUTING.md) documentation, it will tell you about internal structures and concepts.

## License

This project is under the MIT License. See the [LICENSE](LICENSE) file for the
full license text.
