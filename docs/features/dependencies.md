# PR Dependency Management

The tea CLI now includes comprehensive PR dependency management capabilities that allow you to define and manage relationships between pull requests, ensuring they are merged in the correct order.

## Features

### 🔗 **Dependency Relationships**
- **Add Dependencies**: Specify that one PR depends on another being merged first
- **Remove Dependencies**: Remove existing dependency relationships
- **Bidirectional Dependencies**: Create mutual dependency relationships
- **Reason Tracking**: Document why dependencies exist

### 📊 **Dependency Visualization**
- **ASCII Graph**: Visual dependency tree in terminal
- **DOT Format**: Export for Graphviz visualization
- **Mermaid Format**: Modern diagram format for documentation
- **Status Tracking**: See which PRs are ready vs blocked

### 🔍 **Validation & Analysis**
- **Circular Dependency Detection**: Prevent infinite dependency loops
- **Chain Validation**: Verify dependency integrity
- **Impact Analysis**: See which PRs are blocking others
- **Automatic Fixing**: Option to auto-resolve circular dependencies

### 📋 **Status Management**
- **Ready to Merge**: PRs with no pending dependencies
- **Blocked PRs**: PRs waiting on dependencies
- **Dependency Status**: Track satisfaction of each dependency
- **Merge Order**: Clear indication of merge sequence

## Usage Examples

### Adding Dependencies

```bash
# Basic dependency: PR #123 depends on PR #456
tea pulls depends add 123 456

# Add dependency with reason
tea pulls depends add 123 456 --reason "Needs API changes from #456"

# Create bidirectional dependency (mutual dependency)
tea pulls depends add 123 456 --bidirectional --reason "Coordinated feature rollout"

# Skip validation for trusted relationships
tea pulls depends add 123 456 --validate=false
```

### Viewing Dependencies

```bash
# List all dependencies in repository
tea pulls depends list --all

# Show dependencies for specific PR
tea pulls depends list 123

# Show only blocked PRs
tea pulls depends list --blocked

# Show only PRs ready to merge
tea pulls depends list --ready

# Different output formats
tea pulls depends list --all --format json
```

### Dependency Validation

```bash
# Check all dependencies for issues
tea pulls depends check

# Check specific PR dependencies
tea pulls depends check 123

# Verbose validation with details
tea pulls depends check --verbose

# Auto-fix circular dependencies
tea pulls depends check --fix-circular
```

### Dependency Visualization

```bash
# ASCII graph in terminal
tea pulls depends graph

# DOT format for Graphviz
tea pulls depends graph --format dot > dependencies.dot
dot -Tpng dependencies.dot -o dependencies.png

# Mermaid format for documentation
tea pulls depends graph --format mermaid

# Include merged PRs and limit depth
tea pulls depends graph --show-merged --max-depth 3
```

### Removing Dependencies

```bash
# Remove specific dependency
tea pulls depends remove 123 456

# Dependencies are automatically removed when PRs are merged or closed
```

## Command Reference

### `tea pulls depends add <pr-number> <depends-on-pr>`

Add a dependency relationship between pull requests.

**Options:**
- `--reason <text>`: Reason for the dependency relationship
- `--bidirectional`: Create mutual dependency (both PRs depend on each other)
- `--validate`: Validate for circular dependencies (default: true)

**Examples:**
```bash
tea pulls depends add 123 456 --reason "Needs database migration"
tea pulls depends add 123 456 --bidirectional
```

### `tea pulls depends remove <pr-number> <depends-on-pr>`

Remove an existing dependency relationship.

**Examples:**
```bash
tea pulls depends remove 123 456
```

### `tea pulls depends list [pr-number]`

List PR dependencies with filtering options.

**Options:**
- `--all`: Show all PR dependencies in repository
- `--blocked`: Show only blocked PRs (waiting on dependencies)
- `--ready`: Show only PRs ready to merge (no pending dependencies)
- `--format <format>`: Output format (table, list, json)

**Examples:**
```bash
tea pulls depends list --all
tea pulls depends list 123
tea pulls depends list --blocked --format json
```

### `tea pulls depends check [pr-number]`

Validate dependency chains for issues.

**Options:**
- `--fix-circular`: Automatically fix circular dependencies
- `--verbose`: Show detailed validation information

**Examples:**
```bash
tea pulls depends check
tea pulls depends check 123 --verbose
tea pulls depends check --fix-circular
```

### `tea pulls depends graph`

Visualize PR dependency relationships as a graph.

**Options:**
- `--format <format>`: Output format (ascii, dot, mermaid)
- `--show-merged`: Include merged PRs in the graph
- `--max-depth <n>`: Maximum dependency depth to show

**Examples:**
```bash
tea pulls depends graph
tea pulls depends graph --format mermaid --max-depth 3
tea pulls depends graph --format dot --show-merged
```

## Dependency Storage

Dependencies are stored as special comments in PR discussions:

```html
<!-- DEPENDENCY: 123 -> 456 | Bug fix needed first | alice -->
```

This format includes:
- **Source PR**: The PR that has the dependency (123)
- **Target PR**: The PR that must be merged first (456)
- **Reason**: Optional reason for the dependency
- **Creator**: User who created the dependency

## Dependency States

### DependencyStatus Types

- **pending**: Dependency PR not yet merged
- **satisfied**: Dependency PR successfully merged
- **conflict**: Dependency PR closed/rejected
- **circular**: Circular dependency detected

### PR States

- **Ready to Merge**: No pending dependencies
- **Blocked**: Has unresolved dependencies
- **Partially Blocked**: Some dependencies satisfied, others pending

## Visualization Formats

### ASCII Graph
```
PR Dependency Graph (ASCII)
==========================

✅ PR #456: Initial API setup
├── ⏳ PR #123: Feature implementation
│   └── ⏳ PR #789: UI components
└── ⏳ PR #234: Documentation update
```

### DOT Format (Graphviz)
```dot
digraph PRDependencies {
  rankdir=LR;
  node [shape=box];
  
  "PR_456" [label="PR #456\nInitial API setup" fillcolor="lightblue" style="filled"];
  "PR_123" [label="PR #123\nFeature implementation" fillcolor="lightyellow" style="filled"];
  
  "PR_456" -> "PR_123";
}
```

### Mermaid Format
```mermaid
graph LR
  PR_456["PR #456<br/>Initial API setup"]
  PR_123["PR #123<br/>Feature implementation"]
  PR_789["PR #789<br/>UI components"]
  
  PR_456 --> PR_123
  PR_123 --> PR_789
  
  PR_456:::ready
  PR_123:::blocked
  PR_789:::blocked
  
  classDef ready fill:#d4edda,stroke:#28a745
  classDef blocked fill:#fff3cd,stroke:#ffc107
```

## Common Workflows

### Feature Development Chain
```bash
# Create dependency chain for related features
tea pulls depends add 124 123 --reason "UI needs API endpoints"
tea pulls depends add 125 124 --reason "Tests need UI components"
tea pulls depends add 126 125 --reason "Docs need final implementation"

# View the complete chain
tea pulls depends graph
```

### Hotfix Management
```bash
# Critical fix must go first
tea pulls depends add 200 199 --reason "Critical security fix required first"

# Check what's blocked
tea pulls depends list --blocked
```

### Release Coordination
```bash
# Ensure all features are ready before release PR
tea pulls depends add 300 201 --reason "Feature A required for release"
tea pulls depends add 300 202 --reason "Feature B required for release" 
tea pulls depends add 300 203 --reason "Feature C required for release"

# Visualize release readiness
tea pulls depends list 300
```

### Circular Dependency Resolution
```bash
# Detect circular dependencies
tea pulls depends check --verbose

# Automatically fix them
tea pulls depends check --fix-circular

# Verify resolution
tea pulls depends graph
```

## Integration with Existing Workflow

The PR dependency system integrates seamlessly with existing tea CLI commands:

```bash
# Regular PR workflow
tea pulls list
tea pulls create

# Add dependencies as needed
tea pulls depends add 123 456 --reason "Database schema change"

# Check status before merging
tea pulls depends list 123
tea pulls merge 123  # Will succeed only if dependencies are satisfied
```

## Best Practices

### 1. **Document Dependencies**
Always provide clear reasons for dependencies:
```bash
tea pulls depends add 123 456 --reason "Requires new authentication system"
```

### 2. **Use Validation**
Keep validation enabled to prevent circular dependencies:
```bash
tea pulls depends add 123 456 --validate  # Default: true
```

### 3. **Monitor Dependency Health**
Regularly check for issues:
```bash
tea pulls depends check --verbose
```

### 4. **Visualize Complex Chains**
Use graphs to understand complex dependency relationships:
```bash
tea pulls depends graph --format mermaid --max-depth 5
```

### 5. **Clean Up Dependencies**
Dependencies are automatically cleaned when PRs are merged or closed, but you can manually remove them if plans change:
```bash
tea pulls depends remove 123 456
```

### 6. **Use for Release Planning**
Create dependency chains for coordinated releases:
```bash
# All features depend on infrastructure changes
tea pulls depends add 201 100 --reason "Infrastructure update required"
tea pulls depends add 202 100 --reason "Infrastructure update required"
tea pulls depends add 203 100 --reason "Infrastructure update required"
```

## Troubleshooting

### Circular Dependencies
```bash
# Problem: PR A depends on PR B, which depends on PR A
tea pulls depends check --fix-circular
```

### Orphaned Dependencies
```bash
# Problem: Dependencies on closed/merged PRs
tea pulls depends check  # Will show invalid dependencies
tea pulls depends remove 123 456  # Remove manually if needed
```

### Complex Dependency Chains
```bash
# Problem: Hard to understand dependency relationships
tea pulls depends graph --format mermaid --max-depth 10
```

### Performance with Many PRs
```bash
# Problem: Slow dependency operations
tea pulls depends list --format json | jq '.'  # Use JSON for processing
```

This comprehensive PR dependency management system provides powerful tools for coordinating complex development workflows while maintaining clarity and preventing common issues like circular dependencies.