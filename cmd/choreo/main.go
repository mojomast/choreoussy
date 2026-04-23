package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mojomast/choreoussy/pkg/choreo"
)

func main() {
	var (
		spatial = flag.String("spatial", "", "path to graph JSON file")
		laban   = flag.String("laban", "", "path to package history JSON file")
		contact = flag.String("contact", "", "path to graph JSON file")
		report  = flag.String("report", "", "path to combined input JSON file")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: choreo [options]\n\n")
		fmt.Fprintf(os.Stderr, "Choreo — Choreography and Dance Theory for Dependency Health Analysis\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  choreo --spatial graph.json\n")
		fmt.Fprintf(os.Stderr, "  choreo --laban history.json\n")
		fmt.Fprintf(os.Stderr, "  choreo --contact graph.json\n")
		fmt.Fprintf(os.Stderr, "  choreo --report combined.json\n")
		fmt.Fprintf(os.Stderr, "\nIf file path is '-', reads JSON from stdin.\n")
	}
	flag.Parse()

	done := false
	if *spatial != "" {
		done = true
		g, err := readGraph(*spatial)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading graph: %v\n", err)
			os.Exit(1)
		}
		r := choreo.AnalyzeSpatial(g)
		outJSON(r)
	}
	if *laban != "" {
		done = true
		h, err := readHistory(*laban)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading history: %v\n", err)
			os.Exit(1)
		}
		r := choreo.AnalyzeLaban(h)
		outJSON(r)
	}
	if *contact != "" {
		done = true
		g, err := readGraph(*contact)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading graph: %v\n", err)
			os.Exit(1)
		}
		r := choreo.AnalyzeContact(g)
		outJSON(r)
	}
	if *report != "" {
		done = true
		r, err := readReportInput(*report)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading report input: %v\n", err)
			os.Exit(1)
		}
		result := choreo.GenerateReport(r.Graph, r.Histories)
		outJSON(result)
	}

	if !done {
		flag.Usage()
		os.Exit(1)
	}
}

func readGraph(path string) (choreo.Graph, error) {
	data, err := readInput(path)
	if err != nil {
		return choreo.Graph{}, err
	}
	var g choreo.Graph
	if err := json.Unmarshal(data, &g); err != nil {
		return choreo.Graph{}, err
	}
	return g, nil
}

func readHistory(path string) ([]choreo.PackageHistory, error) {
	data, err := readInput(path)
	if err != nil {
		return nil, err
	}
	var h []choreo.PackageHistory
	if err := json.Unmarshal(data, &h); err != nil {
		return nil, err
	}
	return h, nil
}

type reportInput struct {
	Graph     choreo.Graph            `json:"graph"`
	Histories []choreo.PackageHistory `json:"histories"`
}

func readReportInput(path string) (reportInput, error) {
	data, err := readInput(path)
	if err != nil {
		return reportInput{}, err
	}
	var r reportInput
	if err := json.Unmarshal(data, &r); err != nil {
		return reportInput{}, err
	}
	return r, nil
}

func readInput(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

func outJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}
