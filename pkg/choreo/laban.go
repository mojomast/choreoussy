package choreo

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// UpdateEvent represents a single version update.
type UpdateEvent struct {
	Version    string `json:"version"`
	Date       string `json:"date"`
	IsBreaking bool   `json:"is_breaking"`
}

// PackageHistory holds update events for a package.
type PackageHistory struct {
	Name    string        `json:"name"`
	Updates []UpdateEvent `json:"updates"`
}

// LabanProfile holds movement dynamics scores (0-100).
type LabanProfile struct {
	Weight float64 `json:"weight"`
	Time   float64 `json:"time"`
	Space  float64 `json:"space"`
	Flow   float64 `json:"flow"`
	Shape  float64 `json:"shape"`
	Body   float64 `json:"body"`
}

// AnalyzeLaban computes Laban movement profiles for each package.
func AnalyzeLaban(history []PackageHistory) map[string]LabanProfile {
	result := make(map[string]LabanProfile, len(history))
	for _, h := range history {
		result[h.Name] = analyzePackage(h)
	}
	return result
}

func analyzePackage(h PackageHistory) LabanProfile {
	updates := h.Updates
	if len(updates) == 0 {
		return LabanProfile{}
	}

	weight := computeWeight(updates)
	timeScore := computeTime(updates)
	space := computeSpace(updates)
	flow := computeFlow(updates)
	shape := computeShape(updates)
	body := computeBody(updates)

	return LabanProfile{
		Weight: round(weight),
		Time:   round(timeScore),
		Space:  round(space),
		Flow:   round(flow),
		Shape:  round(shape),
		Body:   round(body),
	}
}

// computeWeight: breaking change frequency (0-100).
// More breaking changes = heavier = higher score.
func computeWeight(updates []UpdateEvent) float64 {
	if len(updates) == 0 {
		return 0
	}
	breaking := 0
	for _, u := range updates {
		if u.IsBreaking {
			breaking++
		}
	}
	return float64(breaking) / float64(len(updates)) * 100
}

// computeTime: update cadence regularity (0-100).
// Lower coefficient of variation in inter-update intervals = higher score.
func computeTime(updates []UpdateEvent) float64 {
	if len(updates) < 2 {
		return 50 // neutral with insufficient data
	}
	// Parse dates
	dates := make([]time.Time, 0, len(updates))
	for _, u := range updates {
		t, err := time.Parse("2006-01-02", u.Date)
		if err != nil {
			// Try other common formats
			t, err = time.Parse(time.RFC3339, u.Date)
			if err != nil {
				continue
			}
		}
		dates = append(dates, t)
	}
	if len(dates) < 2 {
		return 50
	}
	// Sort dates
	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[j].Before(dates[i]) {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}
	// Compute intervals in days
	intervals := make([]float64, 0, len(dates)-1)
	for i := 1; i < len(dates); i++ {
		days := dates[i].Sub(dates[i-1]).Hours() / 24
		if days > 0 {
			intervals = append(intervals, days)
		}
	}
	if len(intervals) == 0 {
		return 50
	}
	mean, std := meanStd(intervals)
	if mean == 0 {
		return 100
	}
	cv := std / mean
	// Lower CV = more regular = higher score
	// CV of 0 -> 100, CV >= 2 -> 0
	score := 100 * (1 - math.Min(cv, 2.0)/2.0)
	if score < 0 {
		score = 0
	}
	return score
}

// computeSpace: directional consistency (0-100).
// Monotonically increasing versions = high score.
func computeSpace(updates []UpdateEvent) float64 {
	if len(updates) < 2 {
		return 50
	}
	// Extract major version numbers
	majors := make([]int, 0, len(updates))
	for _, u := range updates {
		major := parseMajor(u.Version)
		majors = append(majors, major)
	}
	// Count non-monotonic steps
	bad := 0
	for i := 1; i < len(majors); i++ {
		if majors[i] < majors[i-1] {
			bad++
		}
	}
	ratio := float64(bad) / float64(len(majors)-1)
	score := 100 * (1 - ratio)
	if score < 0 {
		score = 0
	}
	return score
}

// computeFlow: CI gate density / update friction (0-100).
// Heuristic: more updates with patch-level precision = more bound flow.
func computeFlow(updates []UpdateEvent) float64 {
	if len(updates) == 0 {
		return 50
	}
	// Assume frequent small updates indicate bound flow (controlled release process)
	// and large gaps with major bumps indicate free flow.
	patchCount := 0
	for _, u := range updates {
		parts := strings.Split(u.Version, ".")
		if len(parts) >= 3 {
			patchCount++
		}
	}
	score := float64(patchCount) / float64(len(updates)) * 100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}

// computeShape: API surface change (0-100).
// Heuristic based on version change magnitude.
func computeShape(updates []UpdateEvent) float64 {
	if len(updates) < 2 {
		return 50
	}
	changes := 0.0
	for i := 1; i < len(updates); i++ {
		d := versionDistance(updates[i-1].Version, updates[i].Version)
		changes += d
	}
	avgChange := changes / float64(len(updates)-1)
	// Average change per update; 0 = static (score 100), >= 2 = very plastic (score 0)
	score := 100 * (1 - math.Min(avgChange, 2.0)/2.0)
	if score < 0 {
		score = 0
	}
	return score
}

// computeBody: internal cohesion (0-100).
// Heuristic: consistent update pattern = cohesive.
func computeBody(updates []UpdateEvent) float64 {
	if len(updates) < 2 {
		return 50
	}
	// Use time regularity as a proxy for internal cohesion
	return computeTime(updates)
}

func parseMajor(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) == 0 {
		return 0
	}
	// Strip any leading 'v'
	v := strings.TrimPrefix(parts[0], "v")
	m, _ := strconv.Atoi(v)
	return m
}

// versionDistance returns a rough numeric distance between two semver strings.
func versionDistance(a, b string) float64 {
	ma, miA, pa := parseSemver(a)
	mb, miB, pb := parseSemver(b)
	d := math.Abs(float64(ma-mb)) +
		math.Abs(float64(miA-miB))*0.1 +
		math.Abs(float64(pa-pb))*0.01
	return d
}

func parseSemver(v string) (major, minor, patch int) {
	v = strings.TrimPrefix(v, "v")
	parts := strings.Split(v, ".")
	if len(parts) >= 1 {
		major, _ = strconv.Atoi(parts[0])
	}
	if len(parts) >= 2 {
		minor, _ = strconv.Atoi(parts[1])
	}
	if len(parts) >= 3 {
		patch, _ = strconv.Atoi(parts[2])
	}
	return
}

func meanStd(vals []float64) (mean, std float64) {
	if len(vals) == 0 {
		return 0, 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean = sum / float64(len(vals))
	var sumSq float64
	for _, v := range vals {
		d := v - mean
		sumSq += d * d
	}
	std = math.Sqrt(sumSq / float64(len(vals)))
	return
}
