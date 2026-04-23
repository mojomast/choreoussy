package choreo

import (
	"math"
)

// SpatialReport holds topology formation scores.
type SpatialReport struct {
	Spacing     float64 `json:"spacing"`
	Centrality  float64 `json:"centrality"`
	Clustering  float64 `json:"clustering"`
	Reach       float64 `json:"reach"`
	Overall     float64 `json:"overall"`
}

// AnalyzeSpatial computes spatial topology metrics for the dependency graph.
func AnalyzeSpatial(g Graph) SpatialReport {
	if len(g.Nodes) == 0 {
		return SpatialReport{}
	}

	spacing := computeSpacing(g)
	centrality := computeCentrality(g)
	clustering := computeClustering(g)
	reach := computeReach(g)

	overall := (spacing + centrality + clustering + reach) / 4.0

	return SpatialReport{
		Spacing:    round(spacing),
		Centrality: round(centrality),
		Clustering: round(clustering),
		Reach:      round(reach),
		Overall:    round(overall),
	}
}

// computeSpacing scores depth distribution evenness (0-100).
// Optimal: broad base, tapering top (wedge formation).
func computeSpacing(g Graph) float64 {
	if len(g.Nodes) == 0 {
		return 0
	}
	depths := make(map[int]int)
	maxDepth := 0
	for _, n := range g.Nodes {
		depths[n.Depth]++
		if n.Depth > maxDepth {
			maxDepth = n.Depth
		}
	}
	if maxDepth == 0 {
		return 100
	}
	// Ideal wedge: count decreases as depth increases.
	// Compare actual distribution to ideal linear decrease.
	totalNodes := len(g.Nodes)
	idealSum := 0.0
	actualSum := 0.0
	for d := 0; d <= maxDepth; d++ {
		ideal := float64(totalNodes) * (1.0 - float64(d)/float64(maxDepth+1))
		if ideal < 0 {
			ideal = 0
		}
		actual := float64(depths[d])
		idealSum += ideal
		actualSum += math.Abs(actual - ideal)
	}
	if idealSum == 0 {
		return 100
	}
	score := 100 * (1 - actualSum/idealSum)
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}

// computeCentrality scores hub concentration (0-100).
// Lower concentration of high-centrality nodes = higher score.
func computeCentrality(g Graph) float64 {
	if len(g.Nodes) == 0 {
		return 0
	}
	outDeg := make(map[string]int)
	for _, n := range g.Nodes {
		outDeg[n.Name] = 0
	}
	for _, e := range g.Edges {
		outDeg[e.Source]++
	}

	if len(g.Edges) == 0 {
		return 100
	}

	// Compute variance of out-degree; high variance = bad (one hub dominates)
	var sum, sumSq float64
	for _, d := range outDeg {
		sum += float64(d)
		sumSq += float64(d * d)
	}
	count := float64(len(g.Nodes))
	mean := sum / count
	variance := sumSq/count - mean*mean
	if variance < 0 {
		variance = 0
	}
	// Normalize by star-graph variance: one hub with out-degree count-1, rest 0
	// variance_star = (count-1)^3 / count^2
	maxVar := (count - 1) * (count - 1) * (count - 1) / (count * count)
	if maxVar == 0 {
		return 100
	}
	score := 100 * (1 - variance/maxVar)
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}

// computeClustering scores local clustering coefficient average (0-100).
func computeClustering(g Graph) float64 {
	if len(g.Nodes) == 0 {
		return 0
	}
	adj := g.AdjacencyList()
	nodeIndex := make(map[string]int, len(g.Nodes))
	for i, n := range g.Nodes {
		nodeIndex[n.Name] = i
	}

	// Build edge existence set for O(1) lookup
	edgeSet := make(map[string]struct{}, len(g.Edges))
	for _, e := range g.Edges {
		edgeSet[e.Source+"->"+e.Target] = struct{}{}
	}

	totalClustering := 0.0
	validNodes := 0

	for _, n := range g.Nodes {
		neighbors := adj[n.Name]
		k := len(neighbors)
		if k < 2 {
			continue
		}
		validNodes++
		possible := k * (k - 1)
		actual := 0
		for i := 0; i < k; i++ {
			for j := 0; j < k; j++ {
				if i == j {
					continue
				}
				key := neighbors[i] + "->" + neighbors[j]
				if _, ok := edgeSet[key]; ok {
					actual++
				}
			}
		}
		if possible > 0 {
			totalClustering += float64(actual) / float64(possible)
		}
	}

	if validNodes == 0 {
		return 100 // no clusters possible = perfectly distributed
	}
	avgClustering := totalClustering / float64(validNodes)
	// Scale to 0-100; high clustering isn't inherently bad or good,
	// but extreme clustering is unhealthy. We'll score moderate-high as okay.
	score := avgClustering * 100
	if score > 100 {
		score = 100
	}
	return score
}

// computeReach scores downstream footprint distribution (0-100).
// Lower variance in reach = healthier ensemble.
func computeReach(g Graph) float64 {
	if len(g.Nodes) == 0 {
		return 0
	}
	if len(g.Edges) == 0 {
		return 100
	}
	reaches := make([]int, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		r := g.ReachableCount(n.Name)
		reaches = append(reaches, r)
	}
	var sum, sumSq float64
	for _, r := range reaches {
		sum += float64(r)
		sumSq += float64(r * r)
	}
	count := float64(len(reaches))
	mean := sum / count
	if mean == 0 {
		return 100
	}
	variance := sumSq/count - mean*mean
	if variance < 0 {
		variance = 0
	}
	// Coefficient of variation
	cv := math.Sqrt(variance) / mean
	// Lower CV = better distribution. Typical CV can be >1, so cap it.
	score := 100 * (1 - math.Min(cv, 1.0))
	if score < 0 {
		score = 0
	}
	return score
}

func round(v float64) float64 {
	return math.Round(v*100) / 100
}
