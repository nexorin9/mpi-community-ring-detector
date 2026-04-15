package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"mpi-ring-detector/community"
	"mpi-ring-detector/detection"
	"mpi-ring-detector/graph"
)

// Default threshold for high-risk community score
const DefaultThreshold = 10.0

// Default max patients for large dataset sampling (0 = no limit)
const DefaultMaxPatients = 0

func main() {
	// Parse command line arguments
	inputFile := flag.String("input", "", "Input graph JSON file path")
	outputFile := flag.String("output", "", "Output result JSON file path")
	threshold := flag.Float64("threshold", DefaultThreshold, "Anomaly score threshold")
	format := flag.String("format", "json", "Output format: json, csv, text")
	showStats := flag.Bool("stats", false, "Show graph statistics")
	maxPatients := flag.Int("max-patients", DefaultMaxPatients, "Maximum number of patients to process (for large datasets, 0=no limit)")
	cpuprofile := flag.String("cpuprofile", "", "Write CPU profile to file")
	memprofile := flag.String("memprofile", "", "Write memory profile to file")
	benchmark := flag.Bool("benchmark", false, "Run in benchmark mode and output timing info")
	flag.Parse()

	// Validate input
	if *inputFile == "" {
		fmt.Fprintln(os.Stderr, "Error: --input is required")
		flag.Usage()
		os.Exit(1)
	}

	// Start CPU profiling if requested
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating CPU profile: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting CPU profile: %v\n", err)
			os.Exit(1)
		}
		defer pprof.StopCPUProfile()
	}

	// Record start time for benchmarking
	startTime := time.Now()

	// Load graph from JSON file
	fmt.Printf("Loading graph from %s...\n", *inputFile)
	bg, err := graph.LoadGraphFromJSON(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading graph: %v\n", err)
		os.Exit(1)
	}

	// Apply max patients limit if specified (for large dataset sampling)
	if *maxPatients > 0 && bg.GetPatientCount() > *maxPatients {
		fmt.Printf("Sampling %d patients from %d total (max-patients limit)...\n", *maxPatients, bg.GetPatientCount())
		bg = graph.SamplePatients(bg, *maxPatients)
	}

	// Show stats if requested
	if *showStats {
		stats := bg.GetPatientCount()
		visitCount := bg.GetVisitCount()
		edgeCount := bg.GetEdgeCount()
		fmt.Printf("Graph Statistics:\n")
		fmt.Printf("  Patients: %d\n", stats)
		fmt.Printf("  Visits: %d\n", visitCount)
		fmt.Printf("  Edges: %d\n", edgeCount)
	}

	// Perform Louvain community detection
	fmt.Println("Performing community detection...")
	result := community.LouvainCommunityDetection(bg)
	fmt.Printf("Detected %d communities\n", len(result.Communities))

	// Filter to patient communities (with at least 2 patients)
	patientCommunities := community.GetPatientCommunities(result.Communities)
	fmt.Printf("Patient communities (>=2 patients): %d\n", len(patientCommunities))

	// Rank communities by anomaly score
	fmt.Printf("Analyzing anomalies (threshold: %.2f)...\n", *threshold)
	detectionResult := detection.RankCommunities(result.Communities, bg, *threshold)

	// Display results
	fmt.Printf("\n=== Detection Results ===\n")
	fmt.Printf("Total communities scanned: %d\n", detectionResult.TotalScanned)
	fmt.Printf("High-risk communities (score >= %.2f): %d\n", *threshold, detectionResult.HighRiskCount)

	if len(detectionResult.Communities) > 0 {
		fmt.Printf("\nTop suspicious communities:\n")
		printTopCommunities(detectionResult.Communities, 10)
	}

	// Export results if output file specified
	if *outputFile != "" {
		if err := exportResults(detectionResult, *outputFile, *format); err != nil {
			fmt.Fprintf(os.Stderr, "Error exporting results: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\nResults exported to %s\n", *outputFile)
	}

	// Write memory profile if requested
	if *memprofile != "" {
		f, err := os.Create(*memprofile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating memory profile: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		runtime.GC() // Force garbage collection before profile
		if err := pprof.WriteHeapProfile(f); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing memory profile: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Memory profile written to %s\n", *memprofile)
	}

	// Benchmark output
	elapsed := time.Since(startTime)
	if *benchmark {
		fmt.Printf("\n=== Benchmark Results ===\n")
		fmt.Printf("Total time: %v\n", elapsed)
		fmt.Printf("Patients processed: %d\n", bg.GetPatientCount())
		fmt.Printf("Visits processed: %d\n", bg.GetVisitCount())
		fmt.Printf("Communities detected: %d\n", len(result.Communities))
		if bg.GetPatientCount() > 0 {
			fmt.Printf("Time per 1K patients: %v\n", elapsed.Seconds()*1000/float64(bg.GetPatientCount()))
		}
	}
}

// printTopCommunities prints the top N suspicious communities
func printTopCommunities(communities []detection.CommunityScore, limit int) {
	if limit > len(communities) {
		limit = len(communities)
	}

	fmt.Printf("%-8s %-10s %-10s %-12s %-12s %-15s\n",
		"CommID", "Score", "HighRisk", "VisitOverlap", "AddrOverlap", "Patterns")
	fmt.Println("---------------------------------------------------------------")

	for i := 0; i < limit; i++ {
		c := communities[i]
		patterns := ""
		if len(c.PatternTypes) > 0 {
			for j, p := range c.PatternTypes {
				if j > 0 {
					patterns += ", "
				}
				patterns += detection.GetPatternType(p)
			}
		}

		fmt.Printf("%-8d %-10.2f %-10d %-12d %-12d %-15s\n",
			c.CommunityID, c.Score, c.HighRiskEdges, c.VisitOverlap, c.AddressOverlap, patterns)
	}
}

// exportResults exports detection results to file
func exportResults(result *detection.DetectionResult, outputPath, format string) error {
	switch format {
	case "json":
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(outputPath, data, 0644)

	case "csv":
		// Export as CSV
		f, err := os.Create(outputPath)
		if err != nil {
			return err
		}
		defer f.Close()

		// Write header
		fmt.Fprintln(f, "community_id,score,high_risk_edges,visit_overlap,address_overlap,patient_count,pattern_types")

		// Write data
		for _, c := range result.Communities {
			patterns := ""
			for j, p := range c.PatternTypes {
				if j > 0 {
					patterns += "; "
				}
				patterns += p
			}
			fmt.Fprintf(f, "%d,%.2f,%d,%d,%d,%d,\"%s\"\n",
				c.CommunityID, c.Score, c.HighRiskEdges, c.VisitOverlap, c.AddressOverlap, c.PatientCount, patterns)
		}
		return nil

	case "text":
		// Export as formatted text
		f, err := os.Create(outputPath)
		if err != nil {
			return err
		}
		defer f.Close()

		fmt.Fprintln(f, "=== MPI Ring Detection Results ===")
		fmt.Fprintf(f, "Total scanned: %d\n", result.TotalScanned)
		fmt.Fprintf(f, "High-risk: %d\n\n", result.HighRiskCount)

		for _, c := range result.Communities {
			fmt.Fprintf(f, "Community %d:\n", c.CommunityID)
			fmt.Fprintf(f, "  Score: %.2f\n", c.Score)
			fmt.Fprintf(f, "  High-risk edges: %d\n", c.HighRiskEdges)
			fmt.Fprintf(f, "  Visit overlap: %d\n", c.VisitOverlap)
			fmt.Fprintf(f, "  Address overlap: %d\n", c.AddressOverlap)
			fmt.Fprintf(f, "  Patient count: %d\n", c.PatientCount)
			if len(c.PatternTypes) > 0 {
				fmt.Fprintf(f, "  Patterns: ")
				for j, p := range c.PatternTypes {
					if j > 0 {
						fmt.Fprintf(f, ", ")
					}
					fmt.Fprintf(f, "%s", detection.GetPatternType(p))
				}
				fmt.Fprintln(f)
			}
			if len(c.Edges) > 0 {
				fmt.Fprintln(f, "  Edges:")
				for _, e := range c.Edges {
					fmt.Fprintf(f, "    - %s -> %s: %s\n", e.Source, e.Target, e.Description)
				}
			}
			fmt.Fprintln(f)
		}
		return nil

	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}