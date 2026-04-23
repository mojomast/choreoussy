package choreo

// Report aggregates all choreographic analyses.
type Report struct {
	Spatial SpatialReport           `json:"spatial"`
	Laban   map[string]LabanProfile `json:"laban"`
	Contact []ContactPair           `json:"contact"`
}

// GenerateReport runs spatial, laban, and contact analyses and returns a combined report.
func GenerateReport(g Graph, histories []PackageHistory) Report {
	spatial := AnalyzeSpatial(g)
	laban := AnalyzeLaban(histories)
	contact := AnalyzeContact(g)
	return Report{
		Spatial: spatial,
		Laban:   laban,
		Contact: contact,
	}
}
