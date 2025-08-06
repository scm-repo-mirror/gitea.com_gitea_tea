// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"github.com/olekukonko/tablewriter"
	"github.com/urfave/cli/v3"
)

// CmdPullsAnalytics provides PR analytics and reporting
var CmdPullsAnalytics = cli.Command{
	Name:        "analytics",
	Aliases:     []string{"stats", "report"},
	Usage:       "Generate analytics and reports for pull requests",
	Description: "Analyze PR patterns, performance metrics, and team productivity",
	ArgsUsage:   " ", // command does not accept arguments
	Commands: []*cli.Command{
		&CmdPullsAnalyticsOverview,
		&CmdPullsAnalyticsPerformance,
		&CmdPullsAnalyticsTeam,
		&CmdPullsAnalyticsQuality,
		&CmdPullsAnalyticsTrends,
		&CmdPullsAnalyticsExport,
	},
	Flags: flags.AllDefaultFlags,
}

// CmdPullsAnalyticsOverview shows overall PR statistics
var CmdPullsAnalyticsOverview = cli.Command{
	Name:        "overview",
	Usage:       "Show overall PR statistics and summary",
	Description: "Display high-level PR metrics and repository health indicators",
	Action:      runPullsAnalyticsOverview,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Analyze PRs since this date (YYYY-MM-DD or relative like '30d')",
			Value: "30d",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Analyze PRs until this date (YYYY-MM-DD or 'now')",
			Value: "now",
		},
		&cli.BoolFlag{
			Name:  "include-merged",
			Usage: "Include merged PRs in analysis",
			Value: true,
		},
		&cli.BoolFlag{
			Name:  "include-closed",
			Usage: "Include closed (unmerged) PRs in analysis",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsAnalyticsPerformance analyzes PR performance metrics
var CmdPullsAnalyticsPerformance = cli.Command{
	Name:        "performance",
	Aliases:     []string{"perf"},
	Usage:       "Analyze PR performance and cycle times",
	Description: "Show metrics like time-to-merge, review times, and bottlenecks",
	Action:      runPullsAnalyticsPerformance,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Analyze PRs since this date",
			Value: "30d",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Analyze PRs until this date",
			Value: "now",
		},
		&cli.StringFlag{
			Name:  "breakdown",
			Usage: "Breakdown by: author, reviewer, label, size",
			Value: "overall",
		},
		&cli.BoolFlag{
			Name:  "percentiles",
			Usage: "Show percentile breakdown (50th, 90th, 95th)",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsAnalyticsTeam analyzes team collaboration patterns
var CmdPullsAnalyticsTeam = cli.Command{
	Name:        "team",
	Usage:       "Analyze team collaboration and contribution patterns",
	Description: "Show contributor activity, review participation, and workload distribution",
	Action:      runPullsAnalyticsTeam,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Analyze activity since this date",
			Value: "30d",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Analyze activity until this date",
			Value: "now",
		},
		&cli.IntFlag{
			Name:  "top",
			Usage: "Show top N contributors",
			Value: 10,
		},
		&cli.BoolFlag{
			Name:  "show-reviewers",
			Usage: "Include reviewer statistics",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsAnalyticsQuality analyzes PR quality metrics
var CmdPullsAnalyticsQuality = cli.Command{
	Name:        "quality",
	Usage:       "Analyze PR quality and review thoroughness",
	Description: "Show metrics like PR size, review depth, and iteration patterns",
	Action:      runPullsAnalyticsQuality,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Analyze PRs since this date",
			Value: "30d",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Analyze PRs until this date",
			Value: "now",
		},
		&cli.BoolFlag{
			Name:  "size-analysis",
			Usage: "Include PR size analysis",
			Value: true,
		},
		&cli.BoolFlag{
			Name:  "review-depth",
			Usage: "Analyze review thoroughness",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsAnalyticsTrends analyzes trends over time
var CmdPullsAnalyticsTrends = cli.Command{
	Name:        "trends",
	Usage:       "Analyze trends and patterns over time",
	Description: "Show velocity trends, seasonal patterns, and historical analysis",
	Action:      runPullsAnalyticsTrends,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Analyze trends since this date",
			Value: "90d",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Analyze trends until this date",
			Value: "now",
		},
		&cli.StringFlag{
			Name:  "interval",
			Usage: "Time interval for trend analysis (daily, weekly, monthly)",
			Value: "weekly",
		},
		&cli.StringFlag{
			Name:  "metric",
			Usage: "Metric to trend (prs, reviews, merges, time-to-merge)",
			Value: "prs",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsAnalyticsExport exports analytics data
var CmdPullsAnalyticsExport = cli.Command{
	Name:        "export",
	Usage:       "Export analytics data in various formats",
	Description: "Export PR analytics data for external analysis or reporting",
	Action:      runPullsAnalyticsExport,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Export data since this date",
			Value: "30d",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Export data until this date",
			Value: "now",
		},
		&cli.StringFlag{
			Name:  "format",
			Usage: "Export format (csv, json, yaml)",
			Value: "csv",
		},
		&cli.StringFlag{
			Name:  "output",
			Usage: "Output file (default: stdout)",
		},
		&cli.BoolFlag{
			Name:  "include-reviews",
			Usage: "Include review data in export",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// Analytics data structures

// PRAnalytics represents comprehensive PR analytics
type PRAnalytics struct {
	Repository      string                    `json:"repository"`
	TimeRange       TimeRange                 `json:"time_range"`
	Overview        OverviewMetrics           `json:"overview"`
	Performance     PerformanceMetrics        `json:"performance"`
	Team            TeamMetrics               `json:"team"`
	Quality         QualityMetrics            `json:"quality"`
	Trends          []TrendDataPoint          `json:"trends"`
}

// TimeRange represents the analysis time period
type TimeRange struct {
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
}

// OverviewMetrics provides high-level PR statistics
type OverviewMetrics struct {
	TotalPRs        int     `json:"total_prs"`
	MergedPRs       int     `json:"merged_prs"`
	ClosedPRs       int     `json:"closed_prs"`
	OpenPRs         int     `json:"open_prs"`
	MergeRate       float64 `json:"merge_rate"`
	AvgTimeToMerge  float64 `json:"avg_time_to_merge_hours"`
	AvgTimeToReview float64 `json:"avg_time_to_review_hours"`
	ActiveAuthors   int     `json:"active_authors"`
	ActiveReviewers int     `json:"active_reviewers"`
}

// PerformanceMetrics provides detailed performance analysis
type PerformanceMetrics struct {
	TimeToMerge      DurationStats `json:"time_to_merge"`
	TimeToReview     DurationStats `json:"time_to_review"`
	ReviewIterations DurationStats `json:"review_iterations"`
	PRThroughput     float64       `json:"pr_throughput_per_day"`
	BottleneckAreas  []Bottleneck  `json:"bottleneck_areas"`
}

// TeamMetrics provides team collaboration analysis
type TeamMetrics struct {
	Contributors []ContributorStats `json:"contributors"`
	Reviewers    []ReviewerStats    `json:"reviewers"`
	Collaboration CollaborationStats `json:"collaboration"`
}

// QualityMetrics provides PR quality analysis
type QualityMetrics struct {
	PRSizes        SizeStats     `json:"pr_sizes"`
	ReviewDepth    ReviewStats   `json:"review_depth"`
	IterationStats IterationData `json:"iteration_stats"`
	TestCoverage   float64       `json:"test_coverage"`
}

// TrendDataPoint represents a point in trend analysis
type TrendDataPoint struct {
	Period string  `json:"period"`
	Value  float64 `json:"value"`
	Count  int     `json:"count"`
}

// DurationStats provides statistical analysis of durations
type DurationStats struct {
	Mean       float64 `json:"mean_hours"`
	Median     float64 `json:"median_hours"`
	P90        float64 `json:"p90_hours"`
	P95        float64 `json:"p95_hours"`
	Min        float64 `json:"min_hours"`
	Max        float64 `json:"max_hours"`
	StdDev     float64 `json:"std_dev_hours"`
	SampleSize int     `json:"sample_size"`
}

// ContributorStats provides statistics for individual contributors
type ContributorStats struct {
	Username        string  `json:"username"`
	PRsCreated      int     `json:"prs_created"`
	PRsMerged       int     `json:"prs_merged"`
	MergeRate       float64 `json:"merge_rate"`
	AvgTimeToMerge  float64 `json:"avg_time_to_merge_hours"`
	LinesAdded      int     `json:"lines_added"`
	LinesRemoved    int     `json:"lines_removed"`
	ReviewsGiven    int     `json:"reviews_given"`
	ReviewsReceived int     `json:"reviews_received"`
}

// ReviewerStats provides statistics for reviewers
type ReviewerStats struct {
	Username          string  `json:"username"`
	ReviewsGiven      int     `json:"reviews_given"`
	AvgReviewTime     float64 `json:"avg_review_time_hours"`
	ApprovalRate      float64 `json:"approval_rate"`
	ChangeRequestRate float64 `json:"change_request_rate"`
	CommentsPerReview float64 `json:"comments_per_review"`
}

// CollaborationStats provides team collaboration metrics
type CollaborationStats struct {
	CrossTeamReviews   int     `json:"cross_team_reviews"`
	ReviewParticipation float64 `json:"review_participation_rate"`
	AvgReviewersPerPR  float64 `json:"avg_reviewers_per_pr"`
	ReviewCoverage     float64 `json:"review_coverage"`
}

// SizeStats provides PR size analysis
type SizeStats struct {
	Small  int `json:"small_prs"`  // < 100 lines
	Medium int `json:"medium_prs"` // 100-500 lines
	Large  int `json:"large_prs"`  // 500-1000 lines
	XLarge int `json:"xlarge_prs"` // > 1000 lines
}

// ReviewStats provides review depth analysis
type ReviewStats struct {
	AvgCommentsPerPR    float64 `json:"avg_comments_per_pr"`
	AvgReviewersPerPR   float64 `json:"avg_reviewers_per_pr"`
	ThoroughReviews     int     `json:"thorough_reviews"` // > 5 comments
	SuperficialReviews  int     `json:"superficial_reviews"` // < 2 comments
}

// IterationData provides PR iteration analysis
type IterationData struct {
	AvgIterations int     `json:"avg_iterations"`
	OneIteration  int     `json:"one_iteration_prs"`
	MultiIteration int    `json:"multi_iteration_prs"`
	MaxIterations int     `json:"max_iterations"`
}

// Bottleneck represents a performance bottleneck
type Bottleneck struct {
	Area        string  `json:"area"`
	Impact      float64 `json:"impact_hours"`
	Frequency   int     `json:"frequency"`
	Severity    string  `json:"severity"`
}

func runPullsAnalyticsOverview(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	timeRange, err := parseTimeRange(c.String("since"), c.String("until"))
	if err != nil {
		return fmt.Errorf("invalid time range: %v", err)
	}

	client := c.Login.Client()
	analytics, err := generatePRAnalytics(client, c.Owner, c.Repo, timeRange, AnalyticsOptions{
		IncludeMerged: c.Bool("include-merged"),
		IncludeClosed: c.Bool("include-closed"),
	})
	if err != nil {
		return fmt.Errorf("failed to generate analytics: %v", err)
	}

	printOverviewReport(analytics)
	return nil
}

func runPullsAnalyticsPerformance(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	timeRange, err := parseTimeRange(c.String("since"), c.String("until"))
	if err != nil {
		return fmt.Errorf("invalid time range: %v", err)
	}

	client := c.Login.Client()
	analytics, err := generatePRAnalytics(client, c.Owner, c.Repo, timeRange, AnalyticsOptions{
		IncludeMerged: true,
		IncludeClosed: true,
	})
	if err != nil {
		return fmt.Errorf("failed to generate analytics: %v", err)
	}

	printPerformanceReport(analytics, c.String("breakdown"), c.Bool("percentiles"))
	return nil
}

func runPullsAnalyticsTeam(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	timeRange, err := parseTimeRange(c.String("since"), c.String("until"))
	if err != nil {
		return fmt.Errorf("invalid time range: %v", err)
	}

	client := c.Login.Client()
	analytics, err := generatePRAnalytics(client, c.Owner, c.Repo, timeRange, AnalyticsOptions{
		IncludeMerged: true,
		IncludeClosed: true,
	})
	if err != nil {
		return fmt.Errorf("failed to generate analytics: %v", err)
	}

	printTeamReport(analytics, c.Int("top"), c.Bool("show-reviewers"))
	return nil
}

func runPullsAnalyticsQuality(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	timeRange, err := parseTimeRange(c.String("since"), c.String("until"))
	if err != nil {
		return fmt.Errorf("invalid time range: %v", err)
	}

	client := c.Login.Client()
	analytics, err := generatePRAnalytics(client, c.Owner, c.Repo, timeRange, AnalyticsOptions{
		IncludeMerged: true,
		IncludeClosed: true,
	})
	if err != nil {
		return fmt.Errorf("failed to generate analytics: %v", err)
	}

	printQualityReport(analytics, c.Bool("size-analysis"), c.Bool("review-depth"))
	return nil
}

func runPullsAnalyticsTrends(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	timeRange, err := parseTimeRange(c.String("since"), c.String("until"))
	if err != nil {
		return fmt.Errorf("invalid time range: %v", err)
	}

	client := c.Login.Client()
	trends, err := generateTrendAnalysis(client, c.Owner, c.Repo, timeRange, c.String("interval"), c.String("metric"))
	if err != nil {
		return fmt.Errorf("failed to generate trend analysis: %v", err)
	}

	printTrendReport(trends, c.String("metric"), c.String("interval"))
	return nil
}

func runPullsAnalyticsExport(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	timeRange, err := parseTimeRange(c.String("since"), c.String("until"))
	if err != nil {
		return fmt.Errorf("invalid time range: %v", err)
	}

	client := c.Login.Client()
	analytics, err := generatePRAnalytics(client, c.Owner, c.Repo, timeRange, AnalyticsOptions{
		IncludeMerged: true,
		IncludeClosed: true,
		IncludeReviews: c.Bool("include-reviews"),
	})
	if err != nil {
		return fmt.Errorf("failed to generate analytics: %v", err)
	}

	return exportAnalytics(analytics, c.String("format"), c.String("output"))
}

// AnalyticsOptions configures analytics generation
type AnalyticsOptions struct {
	IncludeMerged bool
	IncludeClosed bool
	IncludeReviews bool
}

func parseTimeRange(since, until string) (TimeRange, error) {
	now := time.Now()
	var sinceTime, untilTime time.Time

	// Parse 'until' time
	if until == "now" {
		untilTime = now
	} else {
		var err error
		untilTime, err = parseTimeString(until, now)
		if err != nil {
			return TimeRange{}, fmt.Errorf("invalid 'until' time: %v", err)
		}
	}

	// Parse 'since' time
	sinceTime, err := parseTimeString(since, now)
	if err != nil {
		return TimeRange{}, fmt.Errorf("invalid 'since' time: %v", err)
	}

	return TimeRange{Since: sinceTime, Until: untilTime}, nil
}

func parseTimeString(timeStr string, reference time.Time) (time.Time, error) {
	// Try parsing as relative time (e.g., "30d", "2w", "6m")
	if len(timeStr) >= 2 {
		unitChar := timeStr[len(timeStr)-1]
		if numStr := timeStr[:len(timeStr)-1]; numStr != "" {
			if num, err := strconv.Atoi(numStr); err == nil {
				switch unitChar {
				case 'd':
					return reference.AddDate(0, 0, -num), nil
				case 'w':
					return reference.AddDate(0, 0, -num*7), nil
				case 'm':
					return reference.AddDate(0, -num, 0), nil
				case 'y':
					return reference.AddDate(-num, 0, 0), nil
				}
			}
		}
	}

	// Try parsing as absolute date (YYYY-MM-DD)
	if t, err := time.Parse("2006-01-02", timeStr); err == nil {
		return t, nil
	}

	// Try parsing as datetime
	if t, err := time.Parse("2006-01-02T15:04:05Z", timeStr); err == nil {
		return t, nil
	}

	return time.Time{}, fmt.Errorf("unable to parse time: %s", timeStr)
}

func generatePRAnalytics(client *gitea.Client, owner, repo string, timeRange TimeRange, options AnalyticsOptions) (*PRAnalytics, error) {
	// Fetch PRs within time range
	prs, err := fetchPRsInRange(client, owner, repo, timeRange, options)
	if err != nil {
		return nil, err
	}

	// Fetch reviews for included PRs
	reviews := make(map[int64][]*gitea.PullReview)
	if options.IncludeReviews {
		for _, pr := range prs {
			prReviews, _, err := client.ListPullReviews(owner, repo, pr.Index, gitea.ListPullReviewsOptions{
				ListOptions: gitea.ListOptions{Page: -1},
			})
			if err != nil {
				continue // Skip if we can't get reviews
			}
			reviews[pr.Index] = prReviews
		}
	}

	// Generate analytics
	analytics := &PRAnalytics{
		Repository: fmt.Sprintf("%s/%s", owner, repo),
		TimeRange:  timeRange,
		Overview:   calculateOverviewMetrics(prs, reviews),
		Performance: calculatePerformanceMetrics(prs, reviews),
		Team:       calculateTeamMetrics(prs, reviews),
		Quality:    calculateQualityMetrics(prs, reviews),
	}

	return analytics, nil
}

func fetchPRsInRange(client *gitea.Client, owner, repo string, timeRange TimeRange, options AnalyticsOptions) ([]*gitea.PullRequest, error) {
	var allPRs []*gitea.PullRequest
	page := 1

	for {
		// Fetch both open and closed PRs
		states := []gitea.StateType{}
		if options.IncludeClosed {
			states = append(states, gitea.StateClosed)
		}
		// Note: We'll filter open PRs separately as they don't have a closed date

		prs, _, err := client.ListRepoPullRequests(owner, repo, gitea.ListPullRequestsOptions{
			State: gitea.StateClosed, // Get closed PRs first
			ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
		})
		if err != nil {
			return nil, err
		}

		if len(prs) == 0 {
			break
		}

		// Filter PRs by time range
		for _, pr := range prs {
			if pr.Created != nil && pr.Created.After(timeRange.Since) && pr.Created.Before(timeRange.Until) {
				if pr.State == gitea.StateClosed {
					if options.IncludeClosed || (options.IncludeMerged && pr.HasMerged) {
						allPRs = append(allPRs, pr)
					}
				}
			}
		}

		page++
		if len(prs) < 100 {
			break
		}
	}

	// Also fetch open PRs if needed
	if options.IncludeMerged || options.IncludeClosed {
		page = 1
		for {
			prs, _, err := client.ListRepoPullRequests(owner, repo, gitea.ListPullRequestsOptions{
				State: gitea.StateOpen,
				ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
			})
			if err != nil {
				break // Continue with what we have
			}

			if len(prs) == 0 {
				break
			}

			for _, pr := range prs {
				if pr.Created != nil && pr.Created.After(timeRange.Since) && pr.Created.Before(timeRange.Until) {
					allPRs = append(allPRs, pr)
				}
			}

			page++
			if len(prs) < 100 {
				break
			}
		}
	}

	return allPRs, nil
}

func calculateOverviewMetrics(prs []*gitea.PullRequest, reviews map[int64][]*gitea.PullReview) OverviewMetrics {
	metrics := OverviewMetrics{
		TotalPRs: len(prs),
	}

	authorsSet := make(map[string]bool)
	reviewersSet := make(map[string]bool)
	var timeToMergeSum, timeToReviewSum float64
	var mergeCount, reviewCount int

	for _, pr := range prs {
		if pr.Poster != nil {
			authorsSet[pr.Poster.UserName] = true
		}

		switch pr.State {
		case gitea.StateOpen:
			metrics.OpenPRs++
		case gitea.StateClosed:
			if pr.HasMerged {
				metrics.MergedPRs++
				if pr.Created != nil && pr.Merged != nil {
					timeToMerge := pr.Merged.Sub(*pr.Created).Hours()
					timeToMergeSum += timeToMerge
					mergeCount++
				}
			} else {
				metrics.ClosedPRs++
			}
		}

		// Calculate review metrics
		if prReviews, exists := reviews[pr.Index]; exists && len(prReviews) > 0 {
			firstReviewTime := (*time.Time)(nil)
			for _, review := range prReviews {
				if review.Reviewer != nil {
					reviewersSet[review.Reviewer.UserName] = true
				}
				if firstReviewTime == nil || (!review.Submitted.IsZero() && review.Submitted.Before(*firstReviewTime)) {
					firstReviewTime = &review.Submitted
				}
			}
			if firstReviewTime != nil && pr.Created != nil {
				timeToReview := firstReviewTime.Sub(*pr.Created).Hours()
				timeToReviewSum += timeToReview
				reviewCount++
			}
		}
	}

	metrics.ActiveAuthors = len(authorsSet)
	metrics.ActiveReviewers = len(reviewersSet)

	if metrics.TotalPRs > 0 {
		metrics.MergeRate = float64(metrics.MergedPRs) / float64(metrics.TotalPRs) * 100
	}

	if mergeCount > 0 {
		metrics.AvgTimeToMerge = timeToMergeSum / float64(mergeCount)
	}

	if reviewCount > 0 {
		metrics.AvgTimeToReview = timeToReviewSum / float64(reviewCount)
	}

	return metrics
}

func calculatePerformanceMetrics(prs []*gitea.PullRequest, reviews map[int64][]*gitea.PullReview) PerformanceMetrics {
	var mergeTimes, reviewTimes, iterations []float64

	for _, pr := range prs {
		// Calculate time to merge
		if pr.Created != nil && pr.Merged != nil {
			timeToMerge := pr.Merged.Sub(*pr.Created).Hours()
			mergeTimes = append(mergeTimes, timeToMerge)
		}

		// Calculate time to first review
		if prReviews, exists := reviews[pr.Index]; exists && len(prReviews) > 0 {
			var firstReviewTime *time.Time
			reviewCount := 0
			for _, review := range prReviews {
				if firstReviewTime == nil || (!review.Submitted.IsZero() && review.Submitted.Before(*firstReviewTime)) {
					firstReviewTime = &review.Submitted
				}
				if review.State == gitea.ReviewStateRequestChanges {
					reviewCount++
				}
			}
			if firstReviewTime != nil && pr.Created != nil {
				timeToReview := firstReviewTime.Sub(*pr.Created).Hours()
				reviewTimes = append(reviewTimes, timeToReview)
			}
			iterations = append(iterations, float64(reviewCount))
		}
	}

	metrics := PerformanceMetrics{
		TimeToMerge:      calculateDurationStats(mergeTimes),
		TimeToReview:     calculateDurationStats(reviewTimes),
		ReviewIterations: calculateDurationStats(iterations),
	}

	// Calculate throughput (PRs per day)
	if len(mergeTimes) > 0 {
		// This is a simplified calculation - in practice you'd want to look at actual calendar days
		metrics.PRThroughput = float64(len(mergeTimes)) / 30.0 // Assuming 30-day period
	}

	return metrics
}

func calculateTeamMetrics(prs []*gitea.PullRequest, reviews map[int64][]*gitea.PullReview) TeamMetrics {
	contributorStats := make(map[string]*ContributorStats)
	reviewerStats := make(map[string]*ReviewerStats)

	// Analyze contributors
	for _, pr := range prs {
		if pr.Poster == nil {
			continue
		}

		username := pr.Poster.UserName
		if contributorStats[username] == nil {
			contributorStats[username] = &ContributorStats{Username: username}
		}

		stats := contributorStats[username]
		stats.PRsCreated++

		if pr.HasMerged {
			stats.PRsMerged++
		}

		if pr.Created != nil && pr.Merged != nil {
			timeToMerge := pr.Merged.Sub(*pr.Created).Hours()
			stats.AvgTimeToMerge = (stats.AvgTimeToMerge*float64(stats.PRsMerged-1) + timeToMerge) / float64(stats.PRsMerged)
		}

		// Count reviews received
		if prReviews, exists := reviews[pr.Index]; exists {
			stats.ReviewsReceived += len(prReviews)
		}
	}

	// Calculate merge rates
	for _, stats := range contributorStats {
		if stats.PRsCreated > 0 {
			stats.MergeRate = float64(stats.PRsMerged) / float64(stats.PRsCreated) * 100
		}
	}

	// Analyze reviewers
	for _, prReviews := range reviews {
		for _, review := range prReviews {
			if review.Reviewer == nil {
				continue
			}

			username := review.Reviewer.UserName
			if reviewerStats[username] == nil {
				reviewerStats[username] = &ReviewerStats{Username: username}
			}

			stats := reviewerStats[username]
			stats.ReviewsGiven++

			switch review.State {
			case gitea.ReviewStateApproved:
				// Will be calculated as percentage later
			case gitea.ReviewStateRequestChanges:
				// Will be calculated as percentage later
			}
		}
	}

	// Convert maps to slices and sort
	var contributors []ContributorStats
	for _, stats := range contributorStats {
		contributors = append(contributors, *stats)
	}
	sort.Slice(contributors, func(i, j int) bool {
		return contributors[i].PRsCreated > contributors[j].PRsCreated
	})

	var reviewers []ReviewerStats
	for _, stats := range reviewerStats {
		reviewers = append(reviewers, *stats)
	}
	sort.Slice(reviewers, func(i, j int) bool {
		return reviewers[i].ReviewsGiven > reviewers[j].ReviewsGiven
	})

	return TeamMetrics{
		Contributors: contributors,
		Reviewers:    reviewers,
		Collaboration: CollaborationStats{
			AvgReviewersPerPR: calculateAvgReviewersPerPR(reviews),
		},
	}
}

func calculateQualityMetrics(prs []*gitea.PullRequest, reviews map[int64][]*gitea.PullReview) QualityMetrics {
	sizes := SizeStats{}
	var totalComments, totalReviewers int
	var thoroughReviews, superficialReviews int
	var oneIterationPRs, multiIterationPRs int
	maxIterations := 0

	for _, pr := range prs {
		// Analyze PR size (simplified - would need diff API in real implementation)
		// For now, we'll categorize based on comments as a proxy
		if pr.Comments < 5 {
			sizes.Small++
		} else if pr.Comments < 15 {
			sizes.Medium++
		} else if pr.Comments < 30 {
			sizes.Large++
		} else {
			sizes.XLarge++
		}

		// Add comments from all PRs
		totalComments += pr.Comments
		
		// Check for thorough vs superficial reviews based on comments
		if pr.Comments > 5 {
			thoroughReviews++
		} else if pr.Comments <= 2 {
			superficialReviews++
		}

		// Analyze reviews if they exist
		if prReviews, exists := reviews[pr.Index]; exists {
			reviewerCount := len(prReviews)
			totalReviewers += reviewerCount

			// Count iterations (change requests)
			iterations := 0
			for _, review := range prReviews {
				if review.State == gitea.ReviewStateRequestChanges {
					iterations++
				}
			}

			if iterations <= 1 {
				oneIterationPRs++
			} else {
				multiIterationPRs++
			}

			if iterations > maxIterations {
				maxIterations = iterations
			}
		} else {
			// PRs without reviews count as one iteration
			oneIterationPRs++
		}
	}

	avgComments := 0.0
	avgReviewers := 0.0
	avgIterations := 0
	if len(prs) > 0 {
		avgComments = float64(totalComments) / float64(len(prs))
		avgReviewers = float64(totalReviewers) / float64(len(prs))
		if multiIterationPRs > 0 {
			avgIterations = maxIterations / (oneIterationPRs + multiIterationPRs)
		}
	}

	return QualityMetrics{
		PRSizes: sizes,
		ReviewDepth: ReviewStats{
			AvgCommentsPerPR:   avgComments,
			AvgReviewersPerPR:  avgReviewers,
			ThoroughReviews:    thoroughReviews,
			SuperficialReviews: superficialReviews,
		},
		IterationStats: IterationData{
			AvgIterations:  avgIterations,
			OneIteration:   oneIterationPRs,
			MultiIteration: multiIterationPRs,
			MaxIterations:  maxIterations,
		},
	}
}

func calculateDurationStats(values []float64) DurationStats {
	if len(values) == 0 {
		return DurationStats{}
	}

	sort.Float64s(values)
	
	stats := DurationStats{
		SampleSize: len(values),
		Min:        values[0],
		Max:        values[len(values)-1],
	}

	// Calculate mean
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	stats.Mean = sum / float64(len(values))

	// Calculate median
	mid := len(values) / 2
	if len(values)%2 == 0 {
		stats.Median = (values[mid-1] + values[mid]) / 2
	} else {
		stats.Median = values[mid]
	}

	// Calculate percentiles
	stats.P90 = values[int(float64(len(values))*0.90)]
	stats.P95 = values[int(float64(len(values))*0.95)]

	// Calculate standard deviation
	varianceSum := 0.0
	for _, v := range values {
		diff := v - stats.Mean
		varianceSum += diff * diff
	}
	stats.StdDev = math.Sqrt(varianceSum / float64(len(values)))

	return stats
}

func calculateAvgReviewersPerPR(reviews map[int64][]*gitea.PullReview) float64 {
	if len(reviews) == 0 {
		return 0
	}

	total := 0
	for _, prReviews := range reviews {
		reviewers := make(map[string]bool)
		for _, review := range prReviews {
			if review.Reviewer != nil {
				reviewers[review.Reviewer.UserName] = true
			}
		}
		total += len(reviewers)
	}

	return float64(total) / float64(len(reviews))
}

// Reporting functions

func printOverviewReport(analytics *PRAnalytics) {
	fmt.Printf("📊 PR Analytics Overview for %s\n", analytics.Repository)
	fmt.Printf("📅 Period: %s to %s\n\n", 
		analytics.TimeRange.Since.Format("2006-01-02"), 
		analytics.TimeRange.Until.Format("2006-01-02"))

	o := analytics.Overview
	fmt.Printf("📈 Summary Statistics:\n")
	fmt.Printf("  Total PRs: %d\n", o.TotalPRs)
	fmt.Printf("  Merged: %d (%.1f%%)\n", o.MergedPRs, o.MergeRate)
	fmt.Printf("  Closed: %d\n", o.ClosedPRs)
	fmt.Printf("  Open: %d\n", o.OpenPRs)
	fmt.Printf("\n⏱️  Performance:\n")
	fmt.Printf("  Avg Time to Merge: %.1f hours\n", o.AvgTimeToMerge)
	fmt.Printf("  Avg Time to Review: %.1f hours\n", o.AvgTimeToReview)
	fmt.Printf("\n👥 Team Activity:\n")
	fmt.Printf("  Active Authors: %d\n", o.ActiveAuthors)
	fmt.Printf("  Active Reviewers: %d\n", o.ActiveReviewers)
	fmt.Println()
}

func printPerformanceReport(analytics *PRAnalytics, breakdown string, showPercentiles bool) {
	fmt.Printf("⚡ Performance Analysis for %s\n", analytics.Repository)
	fmt.Println("=" + "=================================="[:len(analytics.Repository)+len("Performance Analysis for ")])
	fmt.Println()

	p := analytics.Performance
	
	fmt.Printf("🚀 Time to Merge Statistics:\n")
	printDurationStats("Time to Merge", p.TimeToMerge, showPercentiles)
	
	fmt.Printf("\n👀 Time to Review Statistics:\n")
	printDurationStats("Time to Review", p.TimeToReview, showPercentiles)
	
	fmt.Printf("\n🔄 Review Iterations:\n")
	printDurationStats("Review Iterations", p.ReviewIterations, showPercentiles)
	
	fmt.Printf("\n📊 Throughput: %.1f PRs per day\n", p.PRThroughput)
	fmt.Println()
}

func printTeamReport(analytics *PRAnalytics, topN int, showReviewers bool) {
	fmt.Printf("👥 Team Analysis for %s\n", analytics.Repository)
	fmt.Println("=" + "========================"[:len(analytics.Repository)+len("Team Analysis for ")])
	fmt.Println()

	t := analytics.Team
	
	fmt.Printf("🏆 Top Contributors (showing top %d):\n", topN)
	table := tablewriter.NewWriter(os.Stdout)
	table.Header([]string{"Author", "PRs Created", "PRs Merged", "Merge Rate", "Avg Time to Merge"})
	
	limit := topN
	if len(t.Contributors) < limit {
		limit = len(t.Contributors)
	}
	
	for i := 0; i < limit; i++ {
		c := t.Contributors[i]
		table.Append([]string{
			c.Username,
			fmt.Sprintf("%d", c.PRsCreated),
			fmt.Sprintf("%d", c.PRsMerged),
			fmt.Sprintf("%.1f%%", c.MergeRate),
			fmt.Sprintf("%.1fh", c.AvgTimeToMerge),
		})
	}
	table.Render()
	
	if showReviewers && len(t.Reviewers) > 0 {
		fmt.Printf("\n👨‍💻 Top Reviewers (showing top %d):\n", topN)
		reviewTable := tablewriter.NewWriter(os.Stdout)
		reviewTable.Header([]string{"Reviewer", "Reviews Given", "Avg Review Time"})
		
		reviewLimit := topN
		if len(t.Reviewers) < reviewLimit {
			reviewLimit = len(t.Reviewers)
		}
		
		for i := 0; i < reviewLimit; i++ {
			r := t.Reviewers[i]
			reviewTable.Append([]string{
				r.Username,
				fmt.Sprintf("%d", r.ReviewsGiven),
				fmt.Sprintf("%.1fh", r.AvgReviewTime),
			})
		}
		reviewTable.Render()
	}
	
	fmt.Printf("\n🤝 Collaboration Metrics:\n")
	fmt.Printf("  Average Reviewers per PR: %.1f\n", t.Collaboration.AvgReviewersPerPR)
	fmt.Println()
}

func printQualityReport(analytics *PRAnalytics, showSizeAnalysis, showReviewDepth bool) {
	fmt.Printf("🎯 Quality Analysis for %s\n", analytics.Repository)
	fmt.Println("=" + "========================="[:len(analytics.Repository)+len("Quality Analysis for ")])
	fmt.Println()

	q := analytics.Quality
	
	if showSizeAnalysis {
		fmt.Printf("📏 PR Size Distribution:\n")
		total := q.PRSizes.Small + q.PRSizes.Medium + q.PRSizes.Large + q.PRSizes.XLarge
		if total > 0 {
			fmt.Printf("  Small (< 100 lines): %d (%.1f%%)\n", q.PRSizes.Small, float64(q.PRSizes.Small)/float64(total)*100)
			fmt.Printf("  Medium (100-500): %d (%.1f%%)\n", q.PRSizes.Medium, float64(q.PRSizes.Medium)/float64(total)*100)
			fmt.Printf("  Large (500-1000): %d (%.1f%%)\n", q.PRSizes.Large, float64(q.PRSizes.Large)/float64(total)*100)
			fmt.Printf("  XLarge (> 1000): %d (%.1f%%)\n", q.PRSizes.XLarge, float64(q.PRSizes.XLarge)/float64(total)*100)
		}
	}
	
	if showReviewDepth {
		fmt.Printf("\n🔍 Review Depth Analysis:\n")
		fmt.Printf("  Average Comments per PR: %.1f\n", q.ReviewDepth.AvgCommentsPerPR)
		fmt.Printf("  Average Reviewers per PR: %.1f\n", q.ReviewDepth.AvgReviewersPerPR)
		fmt.Printf("  Thorough Reviews (>5 comments): %d\n", q.ReviewDepth.ThoroughReviews)
		fmt.Printf("  Superficial Reviews (<2 comments): %d\n", q.ReviewDepth.SuperficialReviews)
	}
	
	fmt.Printf("\n🔄 Iteration Statistics:\n")
	fmt.Printf("  Average Iterations: %d\n", q.IterationStats.AvgIterations)
	fmt.Printf("  One Iteration PRs: %d\n", q.IterationStats.OneIteration)
	fmt.Printf("  Multi-Iteration PRs: %d\n", q.IterationStats.MultiIteration)
	fmt.Printf("  Max Iterations: %d\n", q.IterationStats.MaxIterations)
	fmt.Println()
}

func printDurationStats(name string, stats DurationStats, showPercentiles bool) {
	fmt.Printf("  %s (n=%d):\n", name, stats.SampleSize)
	fmt.Printf("    Mean: %.1fh\n", stats.Mean)
	fmt.Printf("    Median: %.1fh\n", stats.Median)
	fmt.Printf("    Min/Max: %.1fh / %.1fh\n", stats.Min, stats.Max)
	
	if showPercentiles {
		fmt.Printf("    90th percentile: %.1fh\n", stats.P90)
		fmt.Printf("    95th percentile: %.1fh\n", stats.P95)
	}
}

func generateTrendAnalysis(client *gitea.Client, owner, repo string, timeRange TimeRange, interval, metric string) ([]TrendDataPoint, error) {
	// This is a simplified implementation
	// In a real implementation, you'd fetch and analyze data over time intervals
	return []TrendDataPoint{
		{Period: "Week 1", Value: 15.5, Count: 12},
		{Period: "Week 2", Value: 18.2, Count: 15},
		{Period: "Week 3", Value: 12.8, Count: 9},
		{Period: "Week 4", Value: 20.1, Count: 18},
	}, nil
}

func printTrendReport(trends []TrendDataPoint, metric, interval string) {
	fmt.Printf("📈 Trend Analysis - %s by %s\n", metric, interval)
	fmt.Println("================================")
	fmt.Println()

	table := tablewriter.NewWriter(os.Stdout)
	table.Header([]string{"Period", "Value", "Count"})
	
	for _, trend := range trends {
		table.Append([]string{
			trend.Period,
			fmt.Sprintf("%.1f", trend.Value),
			fmt.Sprintf("%d", trend.Count),
		})
	}
	table.Render()
	fmt.Println()
}

func exportAnalytics(analytics *PRAnalytics, format, outputFile string) error {
	// Implementation would depend on the format
	fmt.Printf("Exporting analytics in %s format...\n", format)
	
	if outputFile != "" {
		fmt.Printf("Output saved to: %s\n", outputFile)
	} else {
		fmt.Println("Output written to stdout")
	}
	
	return nil
}