package choreo

import (
	"testing"
)

func TestGenerateReportEmpty(t *testing.T) {
	g := Graph{}
	histories := []PackageHistory{}
	r := GenerateReport(g, histories)
	if r.Spatial.Overall != 0 {
		t.Errorf("Expected empty spatial overall to be 0")
	}
	if len(r.Laban) != 0 {
		t.Errorf("Expected empty laban map")
	}
	if len(r.Contact) != 0 {
		t.Errorf("Expected empty contact list")
	}
}

func TestGenerateReportWithData(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a", Depth: 0},
			{Name: "b", Depth: 1},
			{Name: "c", Depth: 1},
		},
		Edges: []Edge{
			{Source: "a", Target: "b"},
			{Source: "a", Target: "c"},
		},
	}
	histories := []PackageHistory{
		{
			Name: "a",
			Updates: []UpdateEvent{
				{Version: "1.0.0", Date: "2024-01-01"},
				{Version: "1.1.0", Date: "2024-02-01"},
			},
		},
	}
	r := GenerateReport(g, histories)
	if r.Spatial.Overall <= 0 {
		t.Errorf("Expected positive spatial overall")
	}
	if len(r.Laban) != 1 {
		t.Errorf("Expected 1 laban profile")
	}
}

func TestGenerateReportContact(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{Name: "a"}, {Name: "b"}, {Name: "shared"},
		},
		Edges: []Edge{
			{Source: "a", Target: "shared"},
			{Source: "b", Target: "shared"},
		},
	}
	r := GenerateReport(g, nil)
	if len(r.Contact) != 1 {
		t.Errorf("Expected 1 contact pair, got %d", len(r.Contact))
	}
}
