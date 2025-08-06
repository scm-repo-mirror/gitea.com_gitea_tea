// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"bufio"
	stdctx "context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/olekukonko/tablewriter"
	"github.com/urfave/cli/v3"
)

// CmdPullsDashboard represents the sub-command to show an interactive PR dashboard
var CmdPullsDashboard = cli.Command{
	Name:        "dashboard",
	Aliases:     []string{"dash", "tui"},
	Usage:       "Interactive terminal dashboard for pull requests",
	Description: "Launch an interactive terminal dashboard to manage and monitor pull requests",
	Action:      runPullsDashboard,
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:  "auto-refresh",
			Usage: "Enable automatic refresh every 30 seconds",
			Value: false,
		},
		&cli.IntFlag{
			Name:  "refresh-interval",
			Usage: "Auto-refresh interval in seconds",
			Value: 30,
		},
		&cli.StringFlag{
			Name:  "filter",
			Usage: "Initial filter (open, closed, merged, all)",
			Value: "open",
		},
	},
}

// Dashboard state
type Dashboard struct {
	ctx           *context.TeaContext
	client        *gitea.Client
	prs           []*gitea.PullRequest
	filter        string
	autoRefresh   bool
	refreshTicker *time.Ticker
	running       bool
	lastRefresh   time.Time
}

func runPullsDashboard(ctx stdctx.Context, cmd *cli.Command) error {
	teaCtx := context.InitCommand(cmd)
	teaCtx.Ensure(context.CtxRequirement{RemoteRepo: true})

	dashboard := &Dashboard{
		ctx:         teaCtx,
		client:      teaCtx.Login.Client(),
		filter:      cmd.String("filter"),
		autoRefresh: cmd.Bool("auto-refresh"),
		running:     true,
		lastRefresh: time.Now(),
	}

	// Set up auto-refresh if enabled
	if dashboard.autoRefresh {
		refreshInterval := time.Duration(cmd.Int("refresh-interval")) * time.Second
		dashboard.refreshTicker = time.NewTicker(refreshInterval)
		go dashboard.autoRefreshLoop()
	}

	// Initial data load
	if err := dashboard.refreshPRs(); err != nil {
		return fmt.Errorf("failed to load PRs: %w", err)
	}

	// Start interactive loop
	return dashboard.interactiveLoop()
}

func (d *Dashboard) refreshPRs() error {
	opts := gitea.ListPullRequestsOptions{
		ListOptions: gitea.ListOptions{Page: -1},
	}

	// Apply filter
	switch strings.ToLower(d.filter) {
	case "open":
		opts.State = gitea.StateOpen
	case "closed":
		opts.State = gitea.StateClosed
	case "merged":
		opts.State = gitea.StateClosed // We'll filter merged after fetching
	case "all":
		opts.State = gitea.StateAll
	default:
		opts.State = gitea.StateOpen
	}

	prs, _, err := d.client.ListRepoPullRequests(d.ctx.Owner, d.ctx.Repo, opts)
	if err != nil {
		return err
	}

	// Filter merged PRs if needed
	d.prs = make([]*gitea.PullRequest, 0, len(prs))
	for i := range prs {
		if strings.ToLower(d.filter) == "merged" {
			if prs[i].HasMerged {
				d.prs = append(d.prs, prs[i])
			}
		} else {
			d.prs = append(d.prs, prs[i])
		}
	}

	// Sort by update time (most recent first)
	sort.Slice(d.prs, func(i, j int) bool {
		if d.prs[i].Updated == nil {
			return false
		}
		if d.prs[j].Updated == nil {
			return true
		}
		return d.prs[i].Updated.After(*d.prs[j].Updated)
	})

	d.lastRefresh = time.Now()
	return nil
}

func (d *Dashboard) autoRefreshLoop() {
	for d.running && d.refreshTicker != nil {
		select {
		case <-d.refreshTicker.C:
			d.refreshPRs() // Ignore errors in background refresh
		}
	}
}

func (d *Dashboard) interactiveLoop() error {
	reader := bufio.NewReader(os.Stdin)

	for d.running {
		// Clear screen and show dashboard
		d.clearScreen()
		d.displayDashboard()
		
		fmt.Println("\nOptions:")
		fmt.Println("  r) Refresh data")
		fmt.Println("  f) Change filter")
		fmt.Println("  v) View PR details")
		fmt.Println("  m) Merge PR")
		fmt.Println("  c) Close PR")
		fmt.Println("  a) Approve PR")
		fmt.Println("  t) Toggle auto-refresh")
		fmt.Println("  h) Show help")
		fmt.Println("  q) Quit")
		
		fmt.Print("\nEnter command: ")
		
		input, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		
		command := strings.TrimSpace(strings.ToLower(input))
		
		switch command {
		case "r", "refresh":
			if err := d.refreshPRs(); err != nil {
				fmt.Printf("Error refreshing: %v\nPress Enter to continue...", err)
				reader.ReadString('\n')
			}
			
		case "f", "filter":
			d.changeFilter(reader)
			
		case "v", "view":
			d.viewPR(reader)
			
		case "m", "merge":
			d.mergePR(reader)
			
		case "c", "close":
			d.closePR(reader)
			
		case "a", "approve":
			d.approvePR(reader)
			
		case "t", "toggle":
			d.toggleAutoRefresh()
			
		case "h", "help":
			d.showHelp(reader)
			
		case "q", "quit", "exit":
			d.running = false
			
		default:
			fmt.Printf("Unknown command: %s\nPress Enter to continue...", command)
			reader.ReadString('\n')
		}
	}

	// Cleanup
	if d.refreshTicker != nil {
		d.refreshTicker.Stop()
	}

	return nil
}

func (d *Dashboard) clearScreen() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func (d *Dashboard) displayDashboard() {
	// Header
	fmt.Printf("=== Pull Request Dashboard - %s/%s ===\n", d.ctx.Owner, d.ctx.Repo)
	fmt.Printf("Filter: %s | PRs: %d | Last updated: %s", 
		d.filter, len(d.prs), d.lastRefresh.Format("15:04:05"))
	
	if d.autoRefresh {
		fmt.Print(" (auto-refresh ON)")
	}
	fmt.Println()

	if len(d.prs) == 0 {
		fmt.Println("\nNo pull requests found matching the current filter.")
		return
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.Header([]string{"#", "Title", "Author", "State", "Reviews", "Updated"})

	// Add PR data to table
	for i, pr := range d.prs {
		if i >= 15 { // Limit display to 15 PRs
			break
		}

		state := string(pr.State)
		if pr.HasMerged {
			state = "merged"
		}

		// Get review count (simplified - using comments as proxy)
		reviewCount := strconv.Itoa(pr.Comments)

		// Format update time
		updateTime := "never"
		if pr.Updated != nil {
			updateTime = pr.Updated.Format("Jan 02 15:04")
		}

		// Truncate title if too long
		title := pr.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}

		table.Append([]string{
			fmt.Sprintf("#%d", pr.Index),
			title,
			pr.Poster.UserName,
			state,
			reviewCount,
			updateTime,
		})
	}

	table.Render()

	if len(d.prs) > 15 {
		fmt.Printf("\n... and %d more PRs (showing first 15)\n", len(d.prs)-15)
	}
}

func (d *Dashboard) changeFilter(reader *bufio.Reader) {
	fmt.Println("\nAvailable filters:")
	fmt.Println("  1) open")
	fmt.Println("  2) closed")
	fmt.Println("  3) merged")
	fmt.Println("  4) all")
	fmt.Print("\nEnter new filter (or press Enter to cancel): ")
	
	input, _ := reader.ReadString('\n')
	filter := strings.TrimSpace(input)
	
	if filter == "" {
		return
	}

	switch filter {
	case "1", "open":
		d.filter = "open"
	case "2", "closed":
		d.filter = "closed"
	case "3", "merged":
		d.filter = "merged"
	case "4", "all":
		d.filter = "all"
	default:
		d.filter = filter
	}

	// Refresh with new filter
	d.refreshPRs()
}

func (d *Dashboard) viewPR(reader *bufio.Reader) {
	if len(d.prs) == 0 {
		fmt.Println("No PRs available to view.")
		fmt.Print("Press Enter to continue...")
		reader.ReadString('\n')
		return
	}

	fmt.Print("\nEnter PR number to view: ")
	input, _ := reader.ReadString('\n')
	prNumStr := strings.TrimSpace(input)
	
	if prNumStr == "" {
		return
	}

	prNum, err := strconv.ParseInt(prNumStr, 10, 64)
	if err != nil {
		fmt.Printf("Invalid PR number: %s\nPress Enter to continue...", prNumStr)
		reader.ReadString('\n')
		return
	}

	// Find PR by number
	var targetPR *gitea.PullRequest
	for _, pr := range d.prs {
		if pr.Index == prNum {
			targetPR = pr
			break
		}
	}

	if targetPR == nil {
		fmt.Printf("PR #%d not found in current list\nPress Enter to continue...", prNum)
		reader.ReadString('\n')
		return
	}

	// Get detailed PR info including reviews
	detailedPR, _, err := d.client.GetPullRequest(d.ctx.Owner, d.ctx.Repo, prNum)
	if err != nil {
		fmt.Printf("Error getting PR details: %v\nPress Enter to continue...", err)
		reader.ReadString('\n')
		return
	}

	reviews, _, _ := d.client.ListPullReviews(d.ctx.Owner, d.ctx.Repo, prNum, gitea.ListPullReviewsOptions{})
	ci, _, _ := d.client.GetCombinedStatus(d.ctx.Owner, d.ctx.Repo, detailedPR.Head.Sha)

	// Clear screen and show PR details
	d.clearScreen()
	print.PullDetails(detailedPR, reviews, ci)
	
	fmt.Print("\nPress Enter to return to dashboard...")
	reader.ReadString('\n')
}

func (d *Dashboard) mergePR(reader *bufio.Reader) {
	prNum := d.getPRNumber(reader, "merge")
	if prNum == 0 {
		return
	}

	// Find PR
	var targetPR *gitea.PullRequest
	for _, pr := range d.prs {
		if pr.Index == prNum {
			targetPR = pr
			break
		}
	}

	if targetPR == nil {
		fmt.Printf("PR #%d not found\nPress Enter to continue...", prNum)
		reader.ReadString('\n')
		return
	}

	// Confirm merge
	fmt.Printf("Are you sure you want to merge PR #%d '%s'? (y/N): ", prNum, targetPR.Title)
	input, _ := reader.ReadString('\n')
	if strings.ToLower(strings.TrimSpace(input)) != "y" {
		return
	}

	// Perform merge
	_, _, err := d.client.MergePullRequest(d.ctx.Owner, d.ctx.Repo, prNum, gitea.MergePullRequestOption{
		Style: gitea.MergeStyleMerge,
	})

	if err != nil {
		fmt.Printf("Error merging PR: %v\nPress Enter to continue...", err)
		reader.ReadString('\n')
		return
	}

	fmt.Printf("PR #%d merged successfully!\nPress Enter to continue...", prNum)
	reader.ReadString('\n')

	// Refresh data
	d.refreshPRs()
}

func (d *Dashboard) closePR(reader *bufio.Reader) {
	prNum := d.getPRNumber(reader, "close")
	if prNum == 0 {
		return
	}

	// Confirm close
	fmt.Printf("Are you sure you want to close PR #%d? (y/N): ", prNum)
	input, _ := reader.ReadString('\n')
	if strings.ToLower(strings.TrimSpace(input)) != "y" {
		return
	}

	// Close PR
	state := gitea.StateClosed
	_, _, err := d.client.EditPullRequest(d.ctx.Owner, d.ctx.Repo, prNum, gitea.EditPullRequestOption{
		State: &state,
	})

	if err != nil {
		fmt.Printf("Error closing PR: %v\nPress Enter to continue...", err)
		reader.ReadString('\n')
		return
	}

	fmt.Printf("PR #%d closed successfully!\nPress Enter to continue...", prNum)
	reader.ReadString('\n')

	// Refresh data
	d.refreshPRs()
}

func (d *Dashboard) approvePR(reader *bufio.Reader) {
	prNum := d.getPRNumber(reader, "approve")
	if prNum == 0 {
		return
	}

	// Add review comment
	fmt.Print("Add review comment (optional): ")
	comment, _ := reader.ReadString('\n')
	comment = strings.TrimSpace(comment)

	if comment == "" {
		comment = "Approved via dashboard"
	}

	// Submit review
	_, _, err := d.client.CreatePullReview(d.ctx.Owner, d.ctx.Repo, prNum, gitea.CreatePullReviewOptions{
		State: gitea.ReviewStateApproved,
		Body:  comment,
	})

	if err != nil {
		fmt.Printf("Error approving PR: %v\nPress Enter to continue...", err)
		reader.ReadString('\n')
		return
	}

	fmt.Printf("PR #%d approved successfully!\nPress Enter to continue...", prNum)
	reader.ReadString('\n')
}

func (d *Dashboard) getPRNumber(reader *bufio.Reader, action string) int64 {
	fmt.Printf("\nEnter PR number to %s: ", action)
	input, _ := reader.ReadString('\n')
	prNumStr := strings.TrimSpace(input)
	
	if prNumStr == "" {
		return 0
	}

	prNum, err := strconv.ParseInt(prNumStr, 10, 64)
	if err != nil {
		fmt.Printf("Invalid PR number: %s\nPress Enter to continue...", prNumStr)
		reader.ReadString('\n')
		return 0
	}

	return prNum
}

func (d *Dashboard) toggleAutoRefresh() {
	if d.autoRefresh {
		// Turn off auto-refresh
		d.autoRefresh = false
		if d.refreshTicker != nil {
			d.refreshTicker.Stop()
			d.refreshTicker = nil
		}
		fmt.Println("Auto-refresh disabled")
	} else {
		// Turn on auto-refresh
		d.autoRefresh = true
		d.refreshTicker = time.NewTicker(30 * time.Second)
		go d.autoRefreshLoop()
		fmt.Println("Auto-refresh enabled (30s interval)")
	}
	
	time.Sleep(1 * time.Second) // Brief pause to show message
}

func (d *Dashboard) showHelp(reader *bufio.Reader) {
	d.clearScreen()
	
	fmt.Println("=== Pull Request Dashboard Help ===")
	fmt.Println()
	fmt.Println("COMMANDS:")
	fmt.Println("  r, refresh  - Refresh PR data")
	fmt.Println("  f, filter   - Change PR filter (open/closed/merged/all)")
	fmt.Println("  v, view     - View detailed PR information")
	fmt.Println("  m, merge    - Merge a pull request")
	fmt.Println("  c, close    - Close a pull request")
	fmt.Println("  a, approve  - Approve a pull request")
	fmt.Println("  t, toggle   - Toggle auto-refresh on/off")
	fmt.Println("  h, help     - Show this help message")
	fmt.Println("  q, quit     - Exit dashboard")
	fmt.Println()
	fmt.Println("FEATURES:")
	fmt.Println("  - Real-time PR monitoring")
	fmt.Println("  - Multiple filter options")
	fmt.Println("  - Interactive PR management")
	fmt.Println("  - Auto-refresh capability")
	fmt.Println("  - Detailed PR information display")
	fmt.Println()
	fmt.Println("FILTERS:")
	fmt.Println("  open   - Show only open PRs")
	fmt.Println("  closed - Show only closed (non-merged) PRs")
	fmt.Println("  merged - Show only merged PRs")
	fmt.Println("  all    - Show all PRs")
	fmt.Println()
	
	fmt.Print("Press Enter to return to dashboard...")
	reader.ReadString('\n')
}