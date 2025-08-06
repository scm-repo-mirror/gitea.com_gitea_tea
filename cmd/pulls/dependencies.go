// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"github.com/olekukonko/tablewriter"
	"github.com/urfave/cli/v3"
)

// CmdPullsDepends manages PR dependencies
var CmdPullsDepends = cli.Command{
	Name:        "depends",
	Aliases:     []string{"dep", "dependency"},
	Usage:       "Manage pull request dependencies",
	Description: "Add, remove, and view dependencies between pull requests",
	ArgsUsage:   " ", // command does not accept arguments
	Commands: []*cli.Command{
		&CmdPullsDependsAdd,
		&CmdPullsDependsRemove,
		&CmdPullsDependsList,
		&CmdPullsDependsCheck,
		&CmdPullsDependsGraph,
	},
	Flags: flags.AllDefaultFlags,
}

// CmdPullsDependsAdd adds a dependency between PRs
var CmdPullsDependsAdd = cli.Command{
	Name:        "add",
	Usage:       "Add dependency relationship between PRs",
	Description: "Specify that one PR depends on another PR being merged first",
	ArgsUsage:   "<pr-number> <depends-on-pr>",
	Action:      runPullsDependsAdd,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "bidirectional",
			Usage: "Create bidirectional dependency (mutual dependency)",
		},
		&cli.StringFlag{
			Name:  "reason",
			Usage: "Reason for the dependency relationship",
		},
		&cli.BoolFlag{
			Name:  "validate",
			Usage: "Validate dependency chain for circular references",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsDependsRemove removes a dependency between PRs
var CmdPullsDependsRemove = cli.Command{
	Name:        "remove",
	Aliases:     []string{"rm", "delete"},
	Usage:       "Remove dependency relationship between PRs",
	Description: "Remove an existing dependency relationship",
	ArgsUsage:   "<pr-number> <depends-on-pr>",
	Action:      runPullsDependsRemove,
	Flags: flags.AllDefaultFlags,
}

// CmdPullsDependsList lists PR dependencies
var CmdPullsDependsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List PR dependencies",
	Description: "Show dependency relationships for PRs",
	ArgsUsage:   "[pr-number]",
	Action:      runPullsDependsList,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "all",
			Usage: "Show all PR dependencies in repository",
		},
		&cli.BoolFlag{
			Name:  "blocked",
			Usage: "Show only blocked PRs (PRs waiting on dependencies)",
		},
		&cli.BoolFlag{
			Name:  "ready",
			Usage: "Show only PRs ready to merge (no pending dependencies)",
		},
		&cli.StringFlag{
			Name:  "format",
			Usage: "Output format (table, list, json)",
			Value: "table",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsDependsCheck validates dependency chain
var CmdPullsDependsCheck = cli.Command{
	Name:        "check",
	Usage:       "Check PR dependency chain for issues",
	Description: "Validate dependency chains for circular references and conflicts",
	ArgsUsage:   "[pr-number]",
	Action:      runPullsDependsCheck,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "fix-circular",
			Usage: "Automatically fix circular dependencies by removing problematic links",
		},
		&cli.BoolFlag{
			Name:  "verbose",
			Usage: "Show detailed validation information",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsDependsGraph shows dependency graph
var CmdPullsDependsGraph = cli.Command{
	Name:        "graph",
	Usage:       "Show PR dependency graph",
	Description: "Visualize PR dependency relationships as a graph",
	Action:      runPullsDependsGraph,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "format",
			Usage: "Output format (ascii, dot, mermaid)",
			Value: "ascii",
		},
		&cli.BoolFlag{
			Name:  "show-merged",
			Usage: "Include merged PRs in the graph",
		},
		&cli.IntFlag{
			Name:  "max-depth",
			Usage: "Maximum dependency depth to show",
			Value: 5,
		},
	}, flags.AllDefaultFlags...),
}

// PRDependency represents a dependency relationship between PRs
type PRDependency struct {
	FromPR    int64             `json:"from_pr"`
	ToPR      int64             `json:"to_pr"`
	Reason    string            `json:"reason,omitempty"`
	CreatedAt string            `json:"created_at"`
	CreatedBy string            `json:"created_by"`
	Status    DependencyStatus  `json:"status"`
}

// DependencyStatus represents the status of a dependency
type DependencyStatus string

const (
	// DependencyStatusPending indicates dependency PR not yet merged
	DependencyStatusPending   DependencyStatus = "pending"
	// DependencyStatusSatisfied indicates dependency PR merged
	DependencyStatusSatisfied DependencyStatus = "satisfied"
	// DependencyStatusConflict indicates dependency PR closed/rejected
	DependencyStatusConflict  DependencyStatus = "conflict"
	// DependencyStatusCircular indicates circular dependency detected
	DependencyStatusCircular  DependencyStatus = "circular"
)

// PRDependencyGraph represents the full dependency graph
type PRDependencyGraph struct {
	Dependencies map[int64]*PRDependencyNode `json:"dependencies"`
}

// PRDependencyNode represents a PR node in the dependency graph
type PRDependencyNode struct {
	PR           *gitea.PullRequest  `json:"pr"`
	DependsOn    []int64            `json:"depends_on"`    // PRs this PR depends on
	BlockedBy    []int64            `json:"blocked_by"`    // PRs this PR depends on (same as DependsOn)
	Blocking     []int64            `json:"blocking"`      // PRs that depend on this PR
	Status       DependencyStatus   `json:"status"`
	ReadyToMerge bool              `json:"ready_to_merge"`
}

func runPullsDependsAdd(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	if cmd.Args().Len() != 2 {
		return fmt.Errorf("exactly two PR numbers required: <pr-number> <depends-on-pr>")
	}

	fromPR, err := strconv.ParseInt(cmd.Args().Get(0), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid PR number: %v", err)
	}

	toPR, err := strconv.ParseInt(cmd.Args().Get(1), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid dependency PR number: %v", err)
	}

	if fromPR == toPR {
		return fmt.Errorf("a PR cannot depend on itself")
	}

	client := c.Login.Client()

	// Verify both PRs exist
	pr1, _, err := client.GetPullRequest(c.Owner, c.Repo, fromPR)
	if err != nil {
		return fmt.Errorf("failed to get PR #%d: %v", fromPR, err)
	}

	pr2, _, err := client.GetPullRequest(c.Owner, c.Repo, toPR)
	if err != nil {
		return fmt.Errorf("failed to get dependency PR #%d: %v", toPR, err)
	}

	// Check if PRs are open
	if pr1.State != gitea.StateOpen {
		return fmt.Errorf("PR #%d is not open", fromPR)
	}
	if pr2.State != gitea.StateOpen {
		return fmt.Errorf("dependency PR #%d is not open", toPR)
	}

	// Create dependency
	dependency := PRDependency{
		FromPR:    fromPR,
		ToPR:      toPR,
		Reason:    c.String("reason"),
		CreatedBy: c.Login.User,
		Status:    DependencyStatusPending,
	}

	// Validate for circular dependencies if requested
	if c.Bool("validate") {
		graph, err := buildDependencyGraph(client, c.Owner, c.Repo)
		if err != nil {
			return fmt.Errorf("failed to build dependency graph: %v", err)
		}

		if wouldCreateCircular(graph, fromPR, toPR) {
			return fmt.Errorf("adding this dependency would create a circular reference")
		}
	}

	// Store dependency (using PR comments as storage mechanism)
	err = storeDependency(client, c.Owner, c.Repo, fromPR, dependency)
	if err != nil {
		return fmt.Errorf("failed to store dependency: %v", err)
	}

	fmt.Printf("✅ Added dependency: PR #%d depends on PR #%d\n", fromPR, toPR)
	
	if c.String("reason") != "" {
		fmt.Printf("📝 Reason: %s\n", c.String("reason"))
	}

	// Add bidirectional dependency if requested
	if c.Bool("bidirectional") {
		reverseDependency := PRDependency{
			FromPR:    toPR,
			ToPR:      fromPR,
			Reason:    c.String("reason"),
			CreatedBy: c.Login.User,
			Status:    DependencyStatusPending,
		}

		err = storeDependency(client, c.Owner, c.Repo, toPR, reverseDependency)
		if err != nil {
			fmt.Printf("⚠️  Warning: Failed to create reverse dependency: %v\n", err)
		} else {
			fmt.Printf("✅ Added reverse dependency: PR #%d depends on PR #%d\n", toPR, fromPR)
		}
	}

	return nil
}

func runPullsDependsRemove(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	if cmd.Args().Len() != 2 {
		return fmt.Errorf("exactly two PR numbers required: <pr-number> <depends-on-pr>")
	}

	fromPR, err := strconv.ParseInt(cmd.Args().Get(0), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid PR number: %v", err)
	}

	toPR, err := strconv.ParseInt(cmd.Args().Get(1), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid dependency PR number: %v", err)
	}

	client := c.Login.Client()

	// Remove dependency
	err = removeDependency(client, c.Owner, c.Repo, fromPR, toPR)
	if err != nil {
		return fmt.Errorf("failed to remove dependency: %v", err)
	}

	fmt.Printf("✅ Removed dependency: PR #%d no longer depends on PR #%d\n", fromPR, toPR)
	return nil
}

func runPullsDependsList(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	client := c.Login.Client()

	if c.Bool("all") {
		return listAllDependencies(c, client)
	}

	if cmd.Args().Len() == 0 {
		return listFilteredDependencies(c, client)
	}

	// Show dependencies for specific PR
	prNumber, err := strconv.ParseInt(cmd.Args().Get(0), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid PR number: %v", err)
	}

	return listPRDependencies(c, client, prNumber)
}

func runPullsDependsCheck(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	client := c.Login.Client()

	graph, err := buildDependencyGraph(client, c.Owner, c.Repo)
	if err != nil {
		return fmt.Errorf("failed to build dependency graph: %v", err)
	}

	var prNumber int64 = -1
	if cmd.Args().Len() > 0 {
		prNumber, err = strconv.ParseInt(cmd.Args().Get(0), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid PR number: %v", err)
		}
	}

	issues := validateDependencyGraph(graph, prNumber)
	
	if len(issues) == 0 {
		if prNumber != -1 {
			fmt.Printf("✅ No dependency issues found for PR #%d\n", prNumber)
		} else {
			fmt.Printf("✅ No dependency issues found in repository\n")
		}
		return nil
	}

	fmt.Printf("⚠️  Found %d dependency issues:\n\n", len(issues))
	
	for _, issue := range issues {
		fmt.Printf("• %s\n", issue.Description)
		if c.Bool("verbose") && issue.Details != "" {
			fmt.Printf("  %s\n", issue.Details)
		}
		fmt.Printf("\n")
	}

	if c.Bool("fix-circular") {
		fixed := 0
		for _, issue := range issues {
			if issue.Type == "circular" {
				// Fix circular dependency by removing the link
				err := removeDependency(client, c.Owner, c.Repo, issue.FromPR, issue.ToPR)
				if err == nil {
					fmt.Printf("✅ Fixed circular dependency: removed PR #%d -> PR #%d\n", issue.FromPR, issue.ToPR)
					fixed++
				}
			}
		}
		
		if fixed > 0 {
			fmt.Printf("\n✅ Fixed %d circular dependencies\n", fixed)
		}
	}

	return nil
}

func runPullsDependsGraph(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	client := c.Login.Client()

	graph, err := buildDependencyGraph(client, c.Owner, c.Repo)
	if err != nil {
		return fmt.Errorf("failed to build dependency graph: %v", err)
	}

	format := c.String("format")
	maxDepth := c.Int("max-depth")
	showMerged := c.Bool("show-merged")

	switch format {
	case "ascii":
		return printASCIIGraph(graph, maxDepth, showMerged)
	case "dot":
		return printDotGraph(graph, maxDepth, showMerged)
	case "mermaid":
		return printMermaidGraph(graph, maxDepth, showMerged)
	default:
		return fmt.Errorf("unsupported format: %s (supported: ascii, dot, mermaid)", format)
	}
}

// Helper functions

func storeDependency(client *gitea.Client, owner, repo string, prNumber int64, dependency PRDependency) error {
	// Use PR comments to store dependency information
	// This is a simplified implementation - in practice, you might want to use a dedicated storage
	comment := fmt.Sprintf("<!-- DEPENDENCY: %d -> %d | %s | %s -->", 
		dependency.FromPR, dependency.ToPR, dependency.Reason, dependency.CreatedBy)
	
	_, _, err := client.CreateIssueComment(owner, repo, prNumber, gitea.CreateIssueCommentOption{
		Body: comment,
	})
	
	return err
}

func removeDependency(client *gitea.Client, owner, repo string, fromPR, toPR int64) error {
	// Find and remove dependency comment
	comments, _, err := client.ListIssueComments(owner, repo, fromPR, gitea.ListIssueCommentOptions{})
	if err != nil {
		return err
	}

	dependencyMarker := fmt.Sprintf("<!-- DEPENDENCY: %d -> %d", fromPR, toPR)
	
	for _, comment := range comments {
		if strings.Contains(comment.Body, dependencyMarker) {
			_, err := client.DeleteIssueComment(owner, repo, comment.ID)
			return err
		}
	}

	return fmt.Errorf("dependency not found")
}

func buildDependencyGraph(client *gitea.Client, owner, repo string) (*PRDependencyGraph, error) {
	// Get all open PRs
	prs, _, err := client.ListRepoPullRequests(owner, repo, gitea.ListPullRequestsOptions{
		State: gitea.StateOpen,
		ListOptions: gitea.ListOptions{Page: -1},
	})
	if err != nil {
		return nil, err
	}

	graph := &PRDependencyGraph{
		Dependencies: make(map[int64]*PRDependencyNode),
	}

	// Initialize nodes
	for _, pr := range prs {
		node := &PRDependencyNode{
			PR:           pr,
			DependsOn:    []int64{},
			BlockedBy:    []int64{},
			Blocking:     []int64{},
			Status:       DependencyStatusPending,
			ReadyToMerge: true,
		}
		graph.Dependencies[pr.Index] = node
	}

	// Parse dependencies from comments
	for _, pr := range prs {
		comments, _, err := client.ListIssueComments(owner, repo, pr.Index, gitea.ListIssueCommentOptions{})
		if err != nil {
			continue
		}

		for _, comment := range comments {
			if strings.Contains(comment.Body, "<!-- DEPENDENCY:") {
				dependency := parseDependencyComment(comment.Body)
				if dependency != nil {
					if node, exists := graph.Dependencies[dependency.FromPR]; exists {
						node.DependsOn = append(node.DependsOn, dependency.ToPR)
						node.BlockedBy = append(node.BlockedBy, dependency.ToPR)
						node.ReadyToMerge = false
					}
					if node, exists := graph.Dependencies[dependency.ToPR]; exists {
						node.Blocking = append(node.Blocking, dependency.FromPR)
					}
				}
			}
		}
	}

	return graph, nil
}

func parseDependencyComment(comment string) *PRDependency {
	// Parse comment format: <!-- DEPENDENCY: fromPR -> toPR | reason | creator -->
	if !strings.Contains(comment, "<!-- DEPENDENCY:") {
		return nil
	}

	// Extract content between <!-- DEPENDENCY: and -->
	start := strings.Index(comment, "<!-- DEPENDENCY:")
	end := strings.Index(comment, " -->")
	if start == -1 || end == -1 || end <= start {
		return nil
	}

	content := comment[start+16 : end] // Skip "<!-- DEPENDENCY:"
	parts := strings.Split(content, " | ")
	
	if len(parts) < 1 {
		return nil
	}

	// Parse PR numbers from first part
	prParts := strings.Split(strings.TrimSpace(parts[0]), " -> ")
	if len(prParts) != 2 {
		return nil
	}

	fromPR, err1 := strconv.ParseInt(strings.TrimSpace(prParts[0]), 10, 64)
	toPR, err2 := strconv.ParseInt(strings.TrimSpace(prParts[1]), 10, 64)
	
	if err1 != nil || err2 != nil {
		return nil
	}

	dependency := &PRDependency{
		FromPR: fromPR,
		ToPR:   toPR,
		Status: DependencyStatusPending,
	}

	// Extract reason if present
	if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
		dependency.Reason = strings.TrimSpace(parts[1])
	}

	// Extract creator if present
	if len(parts) > 2 && strings.TrimSpace(parts[2]) != "" {
		dependency.CreatedBy = strings.TrimSpace(parts[2])
	}

	return dependency
}

func wouldCreateCircular(graph *PRDependencyGraph, fromPR, toPR int64) bool {
	// Check if adding fromPR -> toPR would create a cycle
	if fromPR == toPR {
		return true
	}
	
	// Create temporary graph with the new dependency added
	tempGraph := &PRDependencyGraph{Dependencies: make(map[int64]*PRDependencyNode)}
	
	// Copy existing graph
	for k, v := range graph.Dependencies {
		tempGraph.Dependencies[k] = &PRDependencyNode{
			PR:        v.PR,
			DependsOn: append([]int64{}, v.DependsOn...),
			Blocking:  append([]int64{}, v.Blocking...),
			Status:    v.Status,
			ReadyToMerge: v.ReadyToMerge,
		}
	}
	
	// Ensure fromPR exists in temp graph (add it if it doesn't exist)
	if _, exists := tempGraph.Dependencies[fromPR]; !exists {
		tempGraph.Dependencies[fromPR] = &PRDependencyNode{
			PR:        &gitea.PullRequest{Index: fromPR},
			DependsOn: []int64{},
			Blocking:  []int64{},
			Status:    DependencyStatusPending,
			ReadyToMerge: false,
		}
	}
	
	// Add the new dependency
	tempGraph.Dependencies[fromPR].DependsOn = append(tempGraph.Dependencies[fromPR].DependsOn, toPR)
	
	// Check if this creates a cycle by seeing if fromPR can reach itself
	visited := make(map[int64]bool)
	return hasPath(tempGraph, fromPR, fromPR, visited)
}

func hasPath(graph *PRDependencyGraph, from, to int64, visited map[int64]bool) bool {
	if visited[from] {
		return false
	}
	
	visited[from] = true
	
	if node, exists := graph.Dependencies[from]; exists {
		// Follow dependency chain - if this PR depends on others, check if any can reach the target
		for _, dependency := range node.DependsOn {
			if dependency == to || hasPath(graph, dependency, to, visited) {
				return true
			}
		}
	}

	return false
}

// DependencyIssue represents a problem in the dependency graph
type DependencyIssue struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Details     string `json:"details,omitempty"`
	FromPR      int64  `json:"from_pr"`
	ToPR        int64  `json:"to_pr"`
}

func validateDependencyGraph(graph *PRDependencyGraph, prNumber int64) []DependencyIssue {
	var issues []DependencyIssue

	for prNum, node := range graph.Dependencies {
		if prNumber != -1 && prNum != prNumber {
			continue
		}

		// Check for circular dependencies
		visited := make(map[int64]bool)
		if hasCircularDependency(graph, prNum, prNum, visited) {
			issues = append(issues, DependencyIssue{
				Type:        "circular",
				Description: fmt.Sprintf("PR #%d is part of a circular dependency", prNum),
				FromPR:      prNum,
			})
		}

		// Check for invalid dependencies (closed/merged PRs)
		for _, depPR := range node.DependsOn {
			if depNode, exists := graph.Dependencies[depPR]; !exists {
				issues = append(issues, DependencyIssue{
					Type:        "invalid",
					Description: fmt.Sprintf("PR #%d depends on non-existent or closed PR #%d", prNum, depPR),
					FromPR:      prNum,
					ToPR:        depPR,
				})
			} else if depNode.PR.State != gitea.StateOpen {
				issues = append(issues, DependencyIssue{
					Type:        "closed",
					Description: fmt.Sprintf("PR #%d depends on closed PR #%d", prNum, depPR),
					FromPR:      prNum,
					ToPR:        depPR,
				})
			}
		}
	}

	return issues
}

func hasCircularDependency(graph *PRDependencyGraph, start, current int64, visited map[int64]bool) bool {
	if visited[current] {
		return current == start
	}

	visited[current] = true

	if node, exists := graph.Dependencies[current]; exists {
		for _, dep := range node.DependsOn {
			if hasCircularDependency(graph, start, dep, visited) {
				return true
			}
		}
	}

	visited[current] = false
	return false
}

func listAllDependencies(c *context.TeaContext, client *gitea.Client) error {
	graph, err := buildDependencyGraph(client, c.Owner, c.Repo)
	if err != nil {
		return err
	}

	if len(graph.Dependencies) == 0 {
		fmt.Println("No PR dependencies found")
		return nil
	}

	fmt.Println("PR Dependencies")
	fmt.Println("===============")
	fmt.Println()
	
	headers := []string{"PR", "Title", "Depends On", "Blocking", "Status"}
	var values [][]string

	for prNum, node := range graph.Dependencies {
		dependsOn := formatPRList(node.DependsOn)
		blocking := formatPRList(node.Blocking)
		status := "Ready"
		if !node.ReadyToMerge {
			status = "Blocked"
		}

		values = append(values, []string{
			fmt.Sprintf("#%d", prNum),
			truncateDependencyString(node.PR.Title, 40),
			dependsOn,
			blocking,
			status,
		})
	}

	// Create table and output
	table := tablewriter.NewWriter(os.Stdout)
	table.Header(headers)
	for _, row := range values {
		table.Append(row)
	}
	table.Render()
	return nil
}

func listFilteredDependencies(c *context.TeaContext, client *gitea.Client) error {
	graph, err := buildDependencyGraph(client, c.Owner, c.Repo)
	if err != nil {
		return err
	}

	var filteredPRs []*PRDependencyNode

	for _, node := range graph.Dependencies {
		if c.Bool("blocked") && node.ReadyToMerge {
			continue
		}
		if c.Bool("ready") && !node.ReadyToMerge {
			continue
		}
		filteredPRs = append(filteredPRs, node)
	}

	if len(filteredPRs) == 0 {
		if c.Bool("blocked") {
			fmt.Println("No blocked PRs found")
		} else if c.Bool("ready") {
			fmt.Println("No PRs ready to merge found")
		} else {
			fmt.Println("No PR dependencies found")
		}
		return nil
	}

	headers := []string{"PR", "Title", "Depends On", "Status"}
	var values [][]string

	for _, node := range filteredPRs {
		dependsOn := formatPRList(node.DependsOn)
		status := "Ready"
		if !node.ReadyToMerge {
			status = "Blocked"
		}

		values = append(values, []string{
			fmt.Sprintf("#%d", node.PR.Index),
			truncateDependencyString(node.PR.Title, 50),
			dependsOn,
			status,
		})
	}

	// Create table and output
	table := tablewriter.NewWriter(os.Stdout)
	table.Header(headers)
	for _, row := range values {
		table.Append(row)
	}
	table.Render()
	return nil
}

func listPRDependencies(c *context.TeaContext, client *gitea.Client, prNumber int64) error {
	graph, err := buildDependencyGraph(client, c.Owner, c.Repo)
	if err != nil {
		return err
	}

	node, exists := graph.Dependencies[prNumber]
	if !exists {
		return fmt.Errorf("PR #%d not found or not open", prNumber)
	}

	fmt.Printf("Dependencies for PR #%d: %s\n\n", prNumber, node.PR.Title)

	if len(node.DependsOn) > 0 {
		fmt.Printf("📋 Depends on (%d):\n", len(node.DependsOn))
		for _, depPR := range node.DependsOn {
			if depNode, exists := graph.Dependencies[depPR]; exists {
				fmt.Printf("  • PR #%d: %s\n", depPR, depNode.PR.Title)
			} else {
				fmt.Printf("  • PR #%d: (closed/merged)\n", depPR)
			}
		}
		fmt.Println()
	}

	if len(node.Blocking) > 0 {
		fmt.Printf("🚫 Blocking (%d):\n", len(node.Blocking))
		for _, blockedPR := range node.Blocking {
			if blockedNode, exists := graph.Dependencies[blockedPR]; exists {
				fmt.Printf("  • PR #%d: %s\n", blockedPR, blockedNode.PR.Title)
			}
		}
		fmt.Println()
	}

	if node.ReadyToMerge {
		fmt.Printf("✅ Status: Ready to merge\n")
	} else {
		fmt.Printf("⏳ Status: Blocked by dependencies\n")
	}

	return nil
}

func formatPRList(prs []int64) string {
	if len(prs) == 0 {
		return "-"
	}

	var strs []string
	for _, pr := range prs {
		strs = append(strs, fmt.Sprintf("#%d", pr))
	}
	
	if len(strs) <= 3 {
		return strings.Join(strs, ", ")
	}
	
	return fmt.Sprintf("%s, +%d more", strings.Join(strs[:3], ", "), len(strs)-3)
}

func truncateDependencyString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen] // Just cut without ellipsis for very short limits
	}
	return s[:maxLen-3] + "..."
}

func printASCIIGraph(graph *PRDependencyGraph, maxDepth int, showMerged bool) error {
	fmt.Println("PR Dependency Graph (ASCII)")
	fmt.Println("==========================")
	fmt.Println()

	// Find root nodes (PRs with no dependencies)
	var roots []int64
	for prNum, node := range graph.Dependencies {
		if len(node.DependsOn) == 0 {
			roots = append(roots, prNum)
		}
	}

	if len(roots) == 0 {
		fmt.Println("No independent PRs found (all PRs have dependencies)")
		return nil
	}

	for _, root := range roots {
		printNodeRecursive(graph, root, "", true, maxDepth, 0, make(map[int64]bool))
		fmt.Println()
	}

	return nil
}

func printNodeRecursive(graph *PRDependencyGraph, prNum int64, prefix string, isLast bool, maxDepth, currentDepth int, visited map[int64]bool) {
	if currentDepth > maxDepth || visited[prNum] {
		return
	}

	visited[prNum] = true

	node, exists := graph.Dependencies[prNum]
	if !exists {
		return
	}

	// Print current node
	connector := "├── "
	if isLast {
		connector = "└── "
	}

	status := "✅"
	if !node.ReadyToMerge {
		status = "⏳"
	}

	fmt.Printf("%s%s%s PR #%d: %s\n", prefix, connector, status, prNum, truncateDependencyString(node.PR.Title, 60))

	// Print children
	nextPrefix := prefix
	if isLast {
		nextPrefix += "    "
	} else {
		nextPrefix += "│   "
	}

	for i, blockedPR := range node.Blocking {
		isLastChild := i == len(node.Blocking)-1
		printNodeRecursive(graph, blockedPR, nextPrefix, isLastChild, maxDepth, currentDepth+1, visited)
	}
}

func printDotGraph(graph *PRDependencyGraph, maxDepth int, showMerged bool) error {
	fmt.Println("digraph PRDependencies {")
	fmt.Println("  rankdir=LR;")
	fmt.Println("  node [shape=box];")
	fmt.Println()

	// Print nodes
	for prNum, node := range graph.Dependencies {
		color := "lightblue"
		if !node.ReadyToMerge {
			color = "lightyellow"
		}

		fmt.Printf("  \"PR_%d\" [label=\"PR #%d\\n%s\" fillcolor=\"%s\" style=\"filled\"];\n", 
			prNum, prNum, escapeForDot(node.PR.Title), color)
	}

	fmt.Println()

	// Print edges
	for prNum, node := range graph.Dependencies {
		for _, depPR := range node.DependsOn {
			fmt.Printf("  \"PR_%d\" -> \"PR_%d\";\n", depPR, prNum)
		}
	}

	fmt.Println("}")
	return nil
}

func printMermaidGraph(graph *PRDependencyGraph, maxDepth int, showMerged bool) error {
	fmt.Println("graph LR")

	// Print nodes with styling
	for prNum, node := range graph.Dependencies {
		title := strings.ReplaceAll(node.PR.Title, "\"", "'")
		if len(title) > 30 {
			title = title[:27] + "..."
		}

		fmt.Printf("  PR_%d[\"PR #%d<br/>%s\"]\n", prNum, prNum, title)
		
		if !node.ReadyToMerge {
			fmt.Printf("  PR_%d:::blocked\n", prNum)
		} else {
			fmt.Printf("  PR_%d:::ready\n", prNum)
		}
	}

	fmt.Println()

	// Print edges
	for prNum, node := range graph.Dependencies {
		for _, depPR := range node.DependsOn {
			fmt.Printf("  PR_%d --> PR_%d\n", depPR, prNum)
		}
	}

	fmt.Println()
	fmt.Println("  classDef ready fill:#d4edda,stroke:#28a745")
	fmt.Println("  classDef blocked fill:#fff3cd,stroke:#ffc107")

	return nil
}

func escapeForDot(s string) string {
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) > 42 {
		s = strings.TrimSpace(s[:38]) + "..."
	}
	return s
}