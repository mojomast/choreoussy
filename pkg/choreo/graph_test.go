package choreo

import (
	"reflect"
	"sort"
	"testing"
)

func TestAdjacencyList(t *testing.T) {
	tests := []struct {
		name string
		g    Graph
		want map[string][]string
	}{
		{
			name: "empty graph",
			g:    Graph{},
			want: map[string][]string{},
		},
		{
			name: "simple chain",
			g: Graph{
				Nodes: []Node{{Name: "a"}, {Name: "b"}, {Name: "c"}},
				Edges: []Edge{{Source: "a", Target: "b"}, {Source: "b", Target: "c"}},
			},
			want: map[string][]string{"a": {"b"}, "b": {"c"}, "c": {}},
		},
		{
			name: "branch",
			g: Graph{
				Nodes: []Node{{Name: "a"}, {Name: "b"}, {Name: "c"}},
				Edges: []Edge{{Source: "a", Target: "b"}, {Source: "a", Target: "c"}},
			},
			want: map[string][]string{"a": {"b", "c"}, "b": {}, "c": {}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.g.AdjacencyList()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AdjacencyList() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTransitiveClosure(t *testing.T) {
	tests := []struct {
		name string
		g    Graph
		want map[string][]string
	}{
		{
			name: "empty",
			g:    Graph{},
			want: map[string][]string{},
		},
		{
			name: "chain",
			g: Graph{
				Nodes: []Node{{Name: "a"}, {Name: "b"}, {Name: "c"}},
				Edges: []Edge{{Source: "a", Target: "b"}, {Source: "b", Target: "c"}},
			},
			want: map[string][]string{"a": {"b", "c"}, "b": {"c"}, "c": {}},
		},
		{
			name: "diamond",
			g: Graph{
				Nodes: []Node{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}},
				Edges: []Edge{{Source: "a", Target: "b"}, {Source: "a", Target: "c"}, {Source: "b", Target: "d"}, {Source: "c", Target: "d"}},
			},
			want: map[string][]string{"a": {"b", "c", "d"}, "b": {"d"}, "c": {"d"}, "d": {}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.g.TransitiveClosure()
			for k, v := range got {
				gotList := make([]string, 0, len(v))
				for n := range v {
					gotList = append(gotList, n)
				}
				sort.Strings(gotList)
				wantList := tt.want[k]
				if wantList == nil {
					wantList = []string{}
				}
				sort.Strings(wantList)
				if !reflect.DeepEqual(gotList, wantList) {
					t.Errorf("TransitiveClosure[%s] = %v, want %v", k, gotList, wantList)
				}
			}
		})
	}
}

func TestReachableCount(t *testing.T) {
	g := Graph{
		Nodes: []Node{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}},
		Edges: []Edge{{Source: "a", Target: "b"}, {Source: "b", Target: "c"}, {Source: "a", Target: "d"}},
	}
	if got := g.ReachableCount("a"); got != 3 {
		t.Errorf("ReachableCount(a) = %d, want 3", got)
	}
	if got := g.ReachableCount("b"); got != 1 {
		t.Errorf("ReachableCount(b) = %d, want 1", got)
	}
	if got := g.ReachableCount("d"); got != 0 {
		t.Errorf("ReachableCount(d) = %d, want 0", got)
	}
}
