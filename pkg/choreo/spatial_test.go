package choreo

import (
	"testing"
)

func TestAnalyzeSpatialEmpty(t *testing.T) {
	g := Graph{}
	r := AnalyzeSpatial(g)
	if r.Overall != 0 {
		t.Errorf("Expected zero overall for empty graph, got %v", r.Overall)
	}
}

func TestAnalyzeSpatialSingleNode(t *testing.T) {
	g := Graph{
		Nodes: []Node{{Name: "a", Depth: 0}},
	}
	r := AnalyzeSpatial(g)
	if r.Spacing != 100 {
		t.Errorf("Expected spacing 100 for single node, got %v", r.Spacing)
	}
	if r.Centrality != 100 {
		t.Errorf("Expected centrality 100 for single node, got %v", r.Centrality)
	}
}

func TestAnalyzeSpatialChain(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a", Depth: 0},
			{Name: "b", Depth: 1},
			{Name: "c", Depth: 2},
		},
		Edges: []Edge{
			{Source: "a", Target: "b"},
			{Source: "b", Target: "c"},
		},
	}
	r := AnalyzeSpatial(g)
	if r.Spacing < 0 || r.Spacing > 100 {
		t.Errorf("Spacing out of bounds: %v", r.Spacing)
	}
	if r.Centrality < 0 || r.Centrality > 100 {
		t.Errorf("Centrality out of bounds: %v", r.Centrality)
	}
	if r.Reach < 0 || r.Reach > 100 {
		t.Errorf("Reach out of bounds: %v", r.Reach)
	}
	if r.Clustering < 0 || r.Clustering > 100 {
		t.Errorf("Clustering out of bounds: %v", r.Clustering)
	}
}

func TestAnalyzeSpatialStar(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "hub", Depth: 0},
			{Name: "a", Depth: 1},
			{Name: "b", Depth: 1},
			{Name: "c", Depth: 1},
		},
		Edges: []Edge{
			{Source: "hub", Target: "a"},
			{Source: "hub", Target: "b"},
			{Source: "hub", Target: "c"},
		},
	}
	r := AnalyzeSpatial(g)
	// Star graph has high centrality concentration = lower centrality score
	if r.Centrality > 80 {
		t.Errorf("Expected lower centrality for star graph, got %v", r.Centrality)
	}
}

func TestAnalyzeSpatialTriangle(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a", Depth: 0},
			{Name: "b", Depth: 0},
			{Name: "c", Depth: 0},
		},
		Edges: []Edge{
			{Source: "a", Target: "b"},
			{Source: "b", Target: "c"},
			{Source: "c", Target: "a"},
		},
	}
	r := AnalyzeSpatial(g)
	if r.Clustering <= 0 {
		t.Errorf("Expected positive clustering for triangle, got %v", r.Clustering)
	}
}
