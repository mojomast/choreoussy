package choreo

import (
	"testing"
)

func TestAnalyzeContactEmpty(t *testing.T) {
	g := Graph{}
	pairs := AnalyzeContact(g)
	if len(pairs) != 0 {
		t.Errorf("Expected no pairs for empty graph")
	}
}

func TestAnalyzeContactSingleNode(t *testing.T) {
	g := Graph{
		Nodes: []Node{{Name: "a"}},
	}
	pairs := AnalyzeContact(g)
	if len(pairs) != 0 {
		t.Errorf("Expected no pairs for single node")
	}
}

func TestAnalyzeContactDirectEdgeSkipped(t *testing.T) {
	g := Graph{
		Nodes: []Node{{Name: "a"}, {Name: "b"}, {Name: "c"}},
		Edges: []Edge{
			{Source: "a", Target: "b"},
			{Source: "a", Target: "c"},
		},
	}
	pairs := AnalyzeContact(g)
	// a->b and a->c are direct, so no contact pairs (no shared transitive deps)
	if len(pairs) != 0 {
		t.Errorf("Expected no contact pairs, got %d", len(pairs))
	}
}

func TestAnalyzeContactSharedTransitive(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "shared"},
		},
		Edges: []Edge{
			{Source: "a", Target: "shared"},
			{Source: "b", Target: "shared"},
		},
	}
	pairs := AnalyzeContact(g)
	if len(pairs) != 1 {
		t.Fatalf("Expected 1 contact pair, got %d", len(pairs))
	}
	if pairs[0].A != "a" || pairs[0].B != "b" {
		t.Errorf("Expected pair (a,b), got (%s,%s)", pairs[0].A, pairs[0].B)
	}
	if pairs[0].Jaccard != 100 {
		t.Errorf("Expected Jaccard 100 for identical transitive sets, got %v", pairs[0].Jaccard)
	}
}

func TestAnalyzeContactPasDeDeux(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a"}, {Name: "b"}, {Name: "c"},
		},
		Edges: []Edge{
			{Source: "a", Target: "b"},
			{Source: "b", Target: "c"},
			{Source: "c", Target: "a"},
		},
	}
	pairs := AnalyzeContact(g)
	// In a cycle, all pairs have direct edges, so no contact pairs
	if len(pairs) != 0 {
		t.Errorf("Expected no contact pairs in cycle (all direct), got %d", len(pairs))
	}
}

func TestAnalyzeContactBidirectionalIndirect(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"},
		},
		Edges: []Edge{
			{Source: "a", Target: "c"},
			{Source: "b", Target: "c"},
			{Source: "c", Target: "d"},
			{Source: "d", Target: "a"},
			{Source: "d", Target: "b"},
		},
	}
	pairs := AnalyzeContact(g)
	// a and b both reach c and d; d reaches a and b
	// a and b have no direct edge
	found := false
	for _, p := range pairs {
		if (p.A == "a" && p.B == "b") || (p.A == "b" && p.B == "a") {
			found = true
			if !p.PasDeDeux {
				t.Errorf("Expected pas de deux for a and b")
			}
		}
	}
	if !found {
		t.Errorf("Expected contact pair (a,b)")
	}
}
