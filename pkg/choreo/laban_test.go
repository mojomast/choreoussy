package choreo

import (
	"testing"
)

func TestAnalyzeLabanEmpty(t *testing.T) {
	result := AnalyzeLaban(nil)
	if len(result) != 0 {
		t.Errorf("Expected empty result for nil input")
	}
}

func TestAnalyzeLabanNoUpdates(t *testing.T) {
	h := []PackageHistory{
		{Name: "pkg-a"},
	}
	result := AnalyzeLaban(h)
	p, ok := result["pkg-a"]
	if !ok {
		t.Fatalf("Expected profile for pkg-a")
	}
	if p.Weight != 0 || p.Time != 0 {
		t.Errorf("Expected zero scores for empty updates, got %+v", p)
	}
}

func TestAnalyzeLabanWeight(t *testing.T) {
	h := []PackageHistory{
		{
			Name: "pkg-b",
			Updates: []UpdateEvent{
				{Version: "1.0.0", Date: "2024-01-01", IsBreaking: false},
				{Version: "2.0.0", Date: "2024-02-01", IsBreaking: true},
				{Version: "2.1.0", Date: "2024-03-01", IsBreaking: false},
			},
		},
	}
	result := AnalyzeLaban(h)
	p := result["pkg-b"]
	wantWeight := 100.0 / 3.0 * 1.0 // 1 breaking out of 3
	if p.Weight < wantWeight-0.1 || p.Weight > wantWeight+0.1 {
		t.Errorf("Weight = %v, want ~%v", p.Weight, wantWeight)
	}
}

func TestAnalyzeLabanSpace(t *testing.T) {
	h := []PackageHistory{
		{
			Name: "pkg-c",
			Updates: []UpdateEvent{
				{Version: "1.0.0", Date: "2024-01-01"},
				{Version: "2.0.0", Date: "2024-02-01"},
				{Version: "3.0.0", Date: "2024-03-01"},
			},
		},
	}
	result := AnalyzeLaban(h)
	p := result["pkg-c"]
	if p.Space != 100 {
		t.Errorf("Space = %v, want 100 for monotonic versions", p.Space)
	}
}

func TestAnalyzeLabanSpaceReverse(t *testing.T) {
	h := []PackageHistory{
		{
			Name: "pkg-d",
			Updates: []UpdateEvent{
				{Version: "3.0.0", Date: "2024-01-01"},
				{Version: "2.0.0", Date: "2024-02-01"},
				{Version: "1.0.0", Date: "2024-03-01"},
			},
		},
	}
	result := AnalyzeLaban(h)
	p := result["pkg-d"]
	if p.Space != 0 {
		t.Errorf("Space = %v, want 0 for reversed versions", p.Space)
	}
}

func TestAnalyzeLabanTimeRegular(t *testing.T) {
	h := []PackageHistory{
		{
			Name: "pkg-e",
			Updates: []UpdateEvent{
				{Version: "1.0.0", Date: "2024-01-01"},
				{Version: "1.1.0", Date: "2024-02-01"},
				{Version: "1.2.0", Date: "2024-03-01"},
			},
		},
	}
	result := AnalyzeLaban(h)
	p := result["pkg-e"]
	if p.Time < 80 {
		t.Errorf("Time = %v, expected high score for regular cadence", p.Time)
	}
}

func TestAnalyzeLabanTimeIrregular(t *testing.T) {
	h := []PackageHistory{
		{
			Name: "pkg-f",
			Updates: []UpdateEvent{
				{Version: "1.0.0", Date: "2024-01-01"},
				{Version: "2.0.0", Date: "2024-06-01"},
				{Version: "3.0.0", Date: "2024-06-15"},
			},
		},
	}
	result := AnalyzeLaban(h)
	p := result["pkg-f"]
	if p.Time > 60 {
		t.Errorf("Time = %v, expected lower score for irregular cadence", p.Time)
	}
}
