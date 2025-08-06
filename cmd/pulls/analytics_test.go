// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
)

func TestParseTimeRange(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name        string
		since       string
		until       string
		expectError bool
		checkSince  func(time.Time) bool
		checkUntil  func(time.Time) bool
	}{
		{
			name:  "Valid relative time range",
			since: "30d",
			until: "now",
			checkSince: func(t time.Time) bool {
				expected := now.AddDate(0, 0, -30)
				return t.Day() == expected.Day() // Allow for small time differences
			},
			checkUntil: func(t time.Time) bool {
				return t.Sub(now).Abs() < time.Minute
			},
		},
		{
			name:  "Weekly relative time",
			since: "2w",
			until: "now",
			checkSince: func(t time.Time) bool {
				expected := now.AddDate(0, 0, -14)
				return t.Day() == expected.Day()
			},
			checkUntil: func(t time.Time) bool {
				return t.Sub(now).Abs() < time.Minute
			},
		},
		{
			name:  "Monthly relative time",
			since: "3m",
			until: "now",
			checkSince: func(t time.Time) bool {
				expected := now.AddDate(0, -3, 0)
				return t.Month() == expected.Month()
			},
			checkUntil: func(t time.Time) bool {
				return t.Sub(now).Abs() < time.Minute
			},
		},
		{
			name:  "Absolute date",
			since: "2024-01-01",
			until: "2024-01-31",
			checkSince: func(t time.Time) bool {
				return t.Year() == 2024 && t.Month() == 1 && t.Day() == 1
			},
			checkUntil: func(t time.Time) bool {
				return t.Year() == 2024 && t.Month() == 1 && t.Day() == 31
			},
		},
		{
			name:        "Invalid time format",
			since:       "invalid",
			until:       "now",
			expectError: true,
		},
		{
			name:        "Invalid until time",
			since:       "30d",
			until:       "invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timeRange, err := parseTimeRange(tt.since, tt.until)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}
			
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			
			if tt.checkSince != nil && !tt.checkSince(timeRange.Since) {
				t.Errorf("Since time check failed: got %v", timeRange.Since)
			}
			
			if tt.checkUntil != nil && !tt.checkUntil(timeRange.Until) {
				t.Errorf("Until time check failed: got %v", timeRange.Until)
			}
		})
	}
}

func TestParseTimeString(t *testing.T) {
	now := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	
	tests := []struct {
		name     string
		timeStr  string
		expected time.Time
		hasError bool
	}{
		{
			name:     "Days ago",
			timeStr:  "7d",
			expected: now.AddDate(0, 0, -7),
		},
		{
			name:     "Weeks ago", 
			timeStr:  "2w",
			expected: now.AddDate(0, 0, -14),
		},
		{
			name:     "Months ago",
			timeStr:  "1m",
			expected: now.AddDate(0, -1, 0),
		},
		{
			name:     "Years ago",
			timeStr:  "1y",
			expected: now.AddDate(-1, 0, 0),
		},
		{
			name:     "Absolute date",
			timeStr:  "2024-01-01",
			expected: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "Invalid format",
			timeStr:  "invalid",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseTimeString(tt.timeStr, now)
			
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}
			
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			
			if !result.Equal(tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestCalculateOverviewMetrics(t *testing.T) {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	
	// Create test data
	prs := []*gitea.PullRequest{
		{
			Index:     1,
			State:     gitea.StateClosed,
			HasMerged: true,
			Poster:    &gitea.User{UserName: "alice"},
			Created:   &yesterday,
			Merged:    &now,
		},
		{
			Index:     2,
			State:     gitea.StateClosed,
			HasMerged: false,
			Poster:    &gitea.User{UserName: "bob"},
			Created:   &yesterday,
		},
		{
			Index:   3,
			State:   gitea.StateOpen,
			Poster:  &gitea.User{UserName: "charlie"},
			Created: &yesterday,
		},
		{
			Index:     4,
			State:     gitea.StateClosed,
			HasMerged: true,
			Poster:    &gitea.User{UserName: "alice"},
			Created:   &yesterday,
			Merged:    &now,
		},
	}

	reviews := map[int64][]*gitea.PullReview{
		1: {
			{
				Reviewer:  &gitea.User{UserName: "reviewer1"},
				Submitted: now,
			},
		},
		3: {
			{
				Reviewer:  &gitea.User{UserName: "reviewer2"},
				Submitted: now,
			},
		},
	}

	metrics := calculateOverviewMetrics(prs, reviews)

	// Test basic counts
	if metrics.TotalPRs != 4 {
		t.Errorf("Expected TotalPRs = 4, got %d", metrics.TotalPRs)
	}

	if metrics.MergedPRs != 2 {
		t.Errorf("Expected MergedPRs = 2, got %d", metrics.MergedPRs)
	}

	if metrics.ClosedPRs != 1 {
		t.Errorf("Expected ClosedPRs = 1, got %d", metrics.ClosedPRs)
	}

	if metrics.OpenPRs != 1 {
		t.Errorf("Expected OpenPRs = 1, got %d", metrics.OpenPRs)
	}

	// Test merge rate
	expectedMergeRate := float64(2) / float64(4) * 100 // 50%
	if metrics.MergeRate != expectedMergeRate {
		t.Errorf("Expected MergeRate = %.1f, got %.1f", expectedMergeRate, metrics.MergeRate)
	}

	// Test active users
	if metrics.ActiveAuthors != 3 { // alice, bob, charlie
		t.Errorf("Expected ActiveAuthors = 3, got %d", metrics.ActiveAuthors)
	}

	if metrics.ActiveReviewers != 2 { // reviewer1, reviewer2
		t.Errorf("Expected ActiveReviewers = 2, got %d", metrics.ActiveReviewers)
	}

	// Test time calculations
	if metrics.AvgTimeToMerge <= 0 {
		t.Errorf("Expected positive AvgTimeToMerge, got %f", metrics.AvgTimeToMerge)
	}

	if metrics.AvgTimeToReview <= 0 {
		t.Errorf("Expected positive AvgTimeToReview, got %f", metrics.AvgTimeToReview)
	}
}

func TestCalculateDurationStats(t *testing.T) {
	tests := []struct {
		name           string
		values         []float64
		expectedMean   float64
		expectedMedian float64
		expectedMin    float64
		expectedMax    float64
	}{
		{
			name:           "Empty values",
			values:         []float64{},
			expectedMean:   0,
			expectedMedian: 0,
			expectedMin:    0,
			expectedMax:    0,
		},
		{
			name:           "Single value",
			values:         []float64{5.0},
			expectedMean:   5.0,
			expectedMedian: 5.0,
			expectedMin:    5.0,
			expectedMax:    5.0,
		},
		{
			name:           "Multiple values",
			values:         []float64{1, 2, 3, 4, 5},
			expectedMean:   3.0,
			expectedMedian: 3.0,
			expectedMin:    1.0,
			expectedMax:    5.0,
		},
		{
			name:           "Even number of values",
			values:         []float64{1, 2, 4, 5},
			expectedMean:   3.0,
			expectedMedian: 3.0, // (2+4)/2
			expectedMin:    1.0,
			expectedMax:    5.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := calculateDurationStats(tt.values)

			if stats.Mean != tt.expectedMean {
				t.Errorf("Expected Mean = %f, got %f", tt.expectedMean, stats.Mean)
			}

			if stats.Median != tt.expectedMedian {
				t.Errorf("Expected Median = %f, got %f", tt.expectedMedian, stats.Median)
			}

			if len(tt.values) > 0 {
				if stats.Min != tt.expectedMin {
					t.Errorf("Expected Min = %f, got %f", tt.expectedMin, stats.Min)
				}

				if stats.Max != tt.expectedMax {
					t.Errorf("Expected Max = %f, got %f", tt.expectedMax, stats.Max)
				}

				if stats.SampleSize != len(tt.values) {
					t.Errorf("Expected SampleSize = %d, got %d", len(tt.values), stats.SampleSize)
				}
			}
		})
	}
}

func TestCalculateTeamMetrics(t *testing.T) {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	prs := []*gitea.PullRequest{
		{
			Index:     1,
			State:     gitea.StateClosed,
			HasMerged: true,
			Poster:    &gitea.User{UserName: "alice"},
			Created:   &yesterday,
			Merged:    &now,
		},
		{
			Index:     2,
			State:     gitea.StateClosed,
			HasMerged: true,
			Poster:    &gitea.User{UserName: "alice"},
			Created:   &yesterday,
			Merged:    &now,
		},
		{
			Index:     3,
			State:     gitea.StateClosed,
			HasMerged: false,
			Poster:    &gitea.User{UserName: "bob"},
			Created:   &yesterday,
		},
	}

	reviews := map[int64][]*gitea.PullReview{
		1: {
			{
				Reviewer: &gitea.User{UserName: "charlie"},
			},
		},
		2: {
			{
				Reviewer: &gitea.User{UserName: "charlie"},
			},
			{
				Reviewer: &gitea.User{UserName: "diana"},
			},
		},
	}

	metrics := calculateTeamMetrics(prs, reviews)

	// Test contributors
	if len(metrics.Contributors) != 2 { // alice, bob
		t.Errorf("Expected 2 contributors, got %d", len(metrics.Contributors))
	}

	// Find Alice's stats
	var aliceStats *ContributorStats
	for i := range metrics.Contributors {
		if metrics.Contributors[i].Username == "alice" {
			aliceStats = &metrics.Contributors[i]
			break
		}
	}

	if aliceStats == nil {
		t.Fatal("Alice's stats not found")
	}

	if aliceStats.PRsCreated != 2 {
		t.Errorf("Expected Alice PRsCreated = 2, got %d", aliceStats.PRsCreated)
	}

	if aliceStats.PRsMerged != 2 {
		t.Errorf("Expected Alice PRsMerged = 2, got %d", aliceStats.PRsMerged)
	}

	if aliceStats.MergeRate != 100.0 {
		t.Errorf("Expected Alice MergeRate = 100.0, got %f", aliceStats.MergeRate)
	}

	// Test reviewers
	if len(metrics.Reviewers) != 2 { // charlie, diana
		t.Errorf("Expected 2 reviewers, got %d", len(metrics.Reviewers))
	}

	// Find Charlie's stats (should have 2 reviews)
	var charlieStats *ReviewerStats
	for i := range metrics.Reviewers {
		if metrics.Reviewers[i].Username == "charlie" {
			charlieStats = &metrics.Reviewers[i]
			break
		}
	}

	if charlieStats == nil {
		t.Fatal("Charlie's reviewer stats not found")
	}

	if charlieStats.ReviewsGiven != 2 {
		t.Errorf("Expected Charlie ReviewsGiven = 2, got %d", charlieStats.ReviewsGiven)
	}
}

func TestCalculateQualityMetrics(t *testing.T) {
	prs := []*gitea.PullRequest{
		{Index: 1, Comments: 3},  // Small
		{Index: 2, Comments: 10}, // Medium
		{Index: 3, Comments: 20}, // Large
		{Index: 4, Comments: 40}, // XLarge
		{Index: 5, Comments: 2},  // Small
	}

	reviews := map[int64][]*gitea.PullReview{
		1: {
			{State: gitea.ReviewStateApproved},
		},
		2: {
			{State: gitea.ReviewStateRequestChanges},
			{State: gitea.ReviewStateApproved},
		},
		3: {
			{State: gitea.ReviewStateRequestChanges},
		},
	}

	metrics := calculateQualityMetrics(prs, reviews)

	// Test PR sizes
	if metrics.PRSizes.Small != 2 {
		t.Errorf("Expected Small PRs = 2, got %d", metrics.PRSizes.Small)
	}

	if metrics.PRSizes.Medium != 1 {
		t.Errorf("Expected Medium PRs = 1, got %d", metrics.PRSizes.Medium)
	}

	if metrics.PRSizes.Large != 1 {
		t.Errorf("Expected Large PRs = 1, got %d", metrics.PRSizes.Large)
	}

	if metrics.PRSizes.XLarge != 1 {
		t.Errorf("Expected XLarge PRs = 1, got %d", metrics.PRSizes.XLarge)
	}

	// Test review depth
	expectedAvgComments := float64(3+10+20+40+2) / float64(5) // 15.0
	if metrics.ReviewDepth.AvgCommentsPerPR != expectedAvgComments {
		t.Errorf("Expected AvgCommentsPerPR = %f, got %f", expectedAvgComments, metrics.ReviewDepth.AvgCommentsPerPR)
	}

	// Test thorough vs superficial reviews
	if metrics.ReviewDepth.ThoroughReviews != 3 { // PRs with >5 comments
		t.Errorf("Expected ThoroughReviews = 3, got %d", metrics.ReviewDepth.ThoroughReviews)
	}

	if metrics.ReviewDepth.SuperficialReviews != 1 { // PRs with <=2 comments (only PR 5: 2)
		t.Errorf("Expected SuperficialReviews = 1, got %d", metrics.ReviewDepth.SuperficialReviews)
	}
}

func TestCalculateAvgReviewersPerPR(t *testing.T) {
	reviews := map[int64][]*gitea.PullReview{
		1: {
			{Reviewer: &gitea.User{UserName: "alice"}},
			{Reviewer: &gitea.User{UserName: "bob"}},
		},
		2: {
			{Reviewer: &gitea.User{UserName: "charlie"}},
		},
		3: {
			{Reviewer: &gitea.User{UserName: "alice"}},
			{Reviewer: &gitea.User{UserName: "bob"}},
			{Reviewer: &gitea.User{UserName: "charlie"}},
		},
	}

	// PR 1: 2 reviewers, PR 2: 1 reviewer, PR 3: 3 reviewers
	// Average: (2+1+3)/3 = 2.0
	expected := 2.0
	result := calculateAvgReviewersPerPR(reviews)

	if result != expected {
		t.Errorf("Expected %f, got %f", expected, result)
	}
}

func TestCalculateAvgReviewersPerPREmpty(t *testing.T) {
	reviews := map[int64][]*gitea.PullReview{}
	
	expected := 0.0
	result := calculateAvgReviewersPerPR(reviews)

	if result != expected {
		t.Errorf("Expected %f, got %f", expected, result)
	}
}

func TestCalculateAvgReviewersPerPRDuplicates(t *testing.T) {
	// Test that duplicate reviewers in same PR are counted only once
	reviews := map[int64][]*gitea.PullReview{
		1: {
			{Reviewer: &gitea.User{UserName: "alice"}},
			{Reviewer: &gitea.User{UserName: "alice"}}, // Duplicate
			{Reviewer: &gitea.User{UserName: "bob"}},
		},
	}

	// Should count Alice only once: 2 unique reviewers
	expected := 2.0
	result := calculateAvgReviewersPerPR(reviews)

	if result != expected {
		t.Errorf("Expected %f, got %f", expected, result)
	}
}

func TestAnalyticsStructures(t *testing.T) {
	// Test that our analytics structures are properly defined
	analytics := PRAnalytics{
		Repository: "test/repo",
		TimeRange: TimeRange{
			Since: time.Now().AddDate(0, 0, -30),
			Until: time.Now(),
		},
		Overview: OverviewMetrics{
			TotalPRs:  100,
			MergedPRs: 80,
			MergeRate: 80.0,
		},
		Performance: PerformanceMetrics{
			PRThroughput: 2.5,
		},
		Team: TeamMetrics{
			Contributors: []ContributorStats{
				{Username: "alice", PRsCreated: 10},
			},
		},
		Quality: QualityMetrics{
			PRSizes: SizeStats{Small: 50, Medium: 30, Large: 15, XLarge: 5},
		},
	}

	// Basic structure validation
	if analytics.Repository != "test/repo" {
		t.Errorf("Repository field not set correctly")
	}

	if analytics.Overview.TotalPRs != 100 {
		t.Errorf("Overview.TotalPRs not set correctly")
	}

	if len(analytics.Team.Contributors) != 1 {
		t.Errorf("Contributors not set correctly")
	}

	if analytics.Team.Contributors[0].Username != "alice" {
		t.Errorf("Contributor username not set correctly")
	}
}

func TestTrendDataPoint(t *testing.T) {
	trend := TrendDataPoint{
		Period: "Week 1",
		Value:  15.5,
		Count:  12,
	}

	if trend.Period != "Week 1" {
		t.Errorf("Period not set correctly")
	}

	if trend.Value != 15.5 {
		t.Errorf("Value not set correctly")
	}

	if trend.Count != 12 {
		t.Errorf("Count not set correctly")
	}
}

func TestBottleneck(t *testing.T) {
	bottleneck := Bottleneck{
		Area:      "Review Process",
		Impact:    24.5,
		Frequency: 15,
		Severity:  "High",
	}

	if bottleneck.Area != "Review Process" {
		t.Errorf("Area not set correctly")
	}

	if bottleneck.Impact != 24.5 {
		t.Errorf("Impact not set correctly")
	}

	if bottleneck.Frequency != 15 {
		t.Errorf("Frequency not set correctly")
	}

	if bottleneck.Severity != "High" {
		t.Errorf("Severity not set correctly")
	}
}