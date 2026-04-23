package choreo

import (
	"sort"
)

// ContactPair represents ad-hoc coupling between two packages.
type ContactPair struct {
	A         string  `json:"a"`
	B         string  `json:"b"`
	Jaccard   float64 `json:"jaccard"`
	Intimacy  float64 `json:"intimacy"`
	PasDeDeux bool    `json:"pas_de_deux"`
}

// AnalyzeContact detects hidden coupling between packages.
func AnalyzeContact(g Graph) []ContactPair {
	if len(g.Nodes) < 2 {
		return nil
	}
	closure := g.TransitiveClosure()
	nodeNames := make([]string, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		nodeNames = append(nodeNames, n.Name)
	}
	sort.Strings(nodeNames)

	// Build direct edge set for quick lookup
	directEdge := make(map[string]struct{}, len(g.Edges))
	for _, e := range g.Edges {
		directEdge[e.Source+"->"+e.Target] = struct{}{}
	}

	var pairs []ContactPair
	for i := 0; i < len(nodeNames); i++ {
		for j := i + 1; j < len(nodeNames); j++ {
			a := nodeNames[i]
			b := nodeNames[j]

			// Skip if there's a direct edge in either direction
			if _, ok := directEdge[a+"->"+b]; ok {
				continue
			}
			if _, ok := directEdge[b+"->"+a]; ok {
				continue
			}

			setA := closure[a]
			setB := closure[b]

			intersection := 0
			union := make(map[string]struct{})
			for dep := range setA {
				union[dep] = struct{}{}
				if _, ok := setB[dep]; ok {
					intersection++
				}
			}
			for dep := range setB {
				union[dep] = struct{}{}
			}
			unionSize := len(union)
			if unionSize == 0 {
				continue
			}

			jaccard := float64(intersection) / float64(unionSize)
			if jaccard <= 0 {
				continue
			}

			// Intimacy weighted combination
			intimacy := jaccard * 100

			// Pas de deux: bidirectional tight coupling
			_, aReachesB := setA[b]
			_, bReachesA := setB[a]
			pasDeDeux := aReachesB && bReachesA && jaccard >= 0.5

			pairs = append(pairs, ContactPair{
				A:         a,
				B:         b,
				Jaccard:   round(jaccard * 100),
				Intimacy:  round(intimacy),
				PasDeDeux: pasDeDeux,
			})
		}
	}

	// Sort by intimacy descending
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Intimacy > pairs[j].Intimacy
	})

	return pairs
}

// AnalyzeContactWithTransitiveClosure uses precomputed closure data.
func AnalyzeContactWithTransitiveClosure(g Graph, closure map[string]map[string]struct{}) []ContactPair {
	if len(g.Nodes) < 2 {
		return nil
	}
	nodeNames := make([]string, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		nodeNames = append(nodeNames, n.Name)
	}
	sort.Strings(nodeNames)

	directEdge := make(map[string]struct{}, len(g.Edges))
	for _, e := range g.Edges {
		directEdge[e.Source+"->"+e.Target] = struct{}{}
	}

	var pairs []ContactPair
	for i := 0; i < len(nodeNames); i++ {
		for j := i + 1; j < len(nodeNames); j++ {
			a := nodeNames[i]
			b := nodeNames[j]

			if _, ok := directEdge[a+"->"+b]; ok {
				continue
			}
			if _, ok := directEdge[b+"->"+a]; ok {
				continue
			}

			setA := closure[a]
			setB := closure[b]

			intersection := 0
			union := make(map[string]struct{})
			for dep := range setA {
				union[dep] = struct{}{}
				if _, ok := setB[dep]; ok {
					intersection++
				}
			}
			for dep := range setB {
				union[dep] = struct{}{}
			}
			unionSize := len(union)
			if unionSize == 0 {
				continue
			}

			jaccard := float64(intersection) / float64(unionSize)
			if jaccard <= 0 {
				continue
			}

			intimacy := jaccard * 100
			_, aReachesB := setA[b]
			_, bReachesA := setB[a]
			pasDeDeux := aReachesB && bReachesA && jaccard >= 0.5

			pairs = append(pairs, ContactPair{
				A:         a,
				B:         b,
				Jaccard:   round(jaccard * 100),
				Intimacy:  round(intimacy),
				PasDeDeux: pasDeDeux,
			})
		}
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Intimacy > pairs[j].Intimacy
	})

	return pairs
}
