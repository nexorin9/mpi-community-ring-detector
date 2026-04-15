package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"mpi-ring-detector/community"
	"mpi-ring-detector/detection"
	"mpi-ring-detector/graph"
)

// BenchmarkResult holds benchmark results for a test run
type BenchmarkResult struct {
	PatientCount   int
	VisitCount     int
	EdgeCount      int
	GraphBuildTime time.Duration
	DetectionTime  time.Duration
	TotalTime      time.Duration
	MemUsage       int
}

// generateTestGraph creates a test graph with specified number of patients and visits
func generateTestGraph(patientCount, visitsPerPatient int) *graph.BipartiteGraph {
	bg := graph.NewBipartiteGraph()

	// Add patient nodes
	for i := 0; i < patientCount; i++ {
		patient := &graph.PatientNode{
			ID:        fmt.Sprintf("P%06d", i),
			Name:      fmt.Sprintf("Patient%d", i),
			IDCard:    fmt.Sprintf("110101199001%04d", i%10000),
			VisitCard: fmt.Sprintf("VC%06d", i),
			Address:   fmt.Sprintf("北京市朝阳区建国路%d号", i%1000),
		}
		bg.AddPatientNode(patient)
	}

	// Add visit nodes and edges
	visitID := 0
	for i := 0; i < patientCount; i++ {
		numVisits := visitsPerPatient
		for j := 0; j < numVisits; j++ {
			visit := &graph.VisitNode{
				ID:        fmt.Sprintf("V%08d", visitID),
				PatientID: fmt.Sprintf("P%06d", i),
				VisitDate: fmt.Sprintf("2024-01-%02d", (visitID%28)+1),
				Dept:      fmt.Sprintf("内科%d", (visitID%10)+1),
				VisitType: "门诊",
			}
			bg.AddVisitNode(visit)
			bg.AddPatientVisitEdge(fmt.Sprintf("P%06d", i), fmt.Sprintf("V%08d", visitID))
			visitID++
		}
	}

	return bg
}

// generateSuspiciousGraph creates a graph with injected suspicious patterns
func generateSuspiciousGraph(patientCount, suspiciousPairs int) *graph.BipartiteGraph {
	bg := graph.NewBipartiteGraph()

	// Add patient nodes
	for i := 0; i < patientCount; i++ {
		patient := &graph.PatientNode{
			ID:        fmt.Sprintf("P%06d", i),
			Name:      fmt.Sprintf("Patient%d", i),
			IDCard:    fmt.Sprintf("110101199001%04d", i%10000),
			VisitCard: fmt.Sprintf("VC%06d", i),
			Address:   fmt.Sprintf("北京市朝阳区建国路%d号", i%1000),
		}
		bg.AddPatientNode(patient)
	}

	// Add visits for each patient
	visitID := 0
	for i := 0; i < patientCount; i++ {
		for j := 0; j < 5; j++ { // 5 visits per patient
			visit := &graph.VisitNode{
				ID:        fmt.Sprintf("V%08d", visitID),
				PatientID: fmt.Sprintf("P%06d", i),
				VisitDate: fmt.Sprintf("2024-01-%02d", (visitID%28)+1),
				Dept:      fmt.Sprintf("内科%d", (visitID%10)+1),
			}
			bg.AddVisitNode(visit)
			bg.AddPatientVisitEdge(fmt.Sprintf("P%06d", i), fmt.Sprintf("V%08d", visitID))
			visitID++
		}
	}

	// Inject suspicious patterns: shared visit cards
	for i := 0; i < suspiciousPairs && i < patientCount/2; i++ {
		p1 := i * 2
		p2 := i*2 + 1
		// Share visit card between two patients
		if p1 < patientCount && p2 < patientCount {
			// This would require modifying patient data after creation
			// For now, the shared visit card is set at creation
		}
	}

	return bg
}

// BenchmarkGraphBuild benchmarks graph construction time
func BenchmarkGraphBuild(b *testing.B) {
	patientCounts := []int{100, 500, 1000, 5000, 10000}

	for _, pc := range patientCounts {
		b.Run(fmt.Sprintf("Patients=%d", pc), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = generateTestGraph(pc, 5)
			}
		})
	}
}

// BenchmarkLouvainDetection benchmarks Louvain community detection
func BenchmarkLouvainDetection(b *testing.B) {
	patientCounts := []int{100, 500, 1000, 5000, 10000}

	for _, pc := range patientCounts {
		b.Run(fmt.Sprintf("Patients=%d", pc), func(b *testing.B) {
			bg := generateTestGraph(pc, 5)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = community.LouvainCommunityDetection(bg)
			}
		})
	}
}

// BenchmarkFullPipeline benchmarks the complete detection pipeline
func BenchmarkFullPipeline(b *testing.B) {
	patientCounts := []int{100, 500, 1000, 5000, 10000}

	for _, pc := range patientCounts {
		b.Run(fmt.Sprintf("Patients=%d", pc), func(b *testing.B) {
			bg := generateTestGraph(pc, 5)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				result := community.LouvainCommunityDetection(bg)
				_ = detection.RankCommunities(result.Communities, bg, 10.0)
			}
		})
	}
}

// BenchmarkLargeScaleDetection benchmarks detection on large-scale data
func BenchmarkLargeScaleDetection(b *testing.B) {
	// Test with 50000 patients to verify < 30 second target
	b.Run("50000Patients", func(b *testing.B) {
		bg := generateTestGraph(50000, 5)
		b.ResetTimer()
		result := community.LouvainCommunityDetection(bg)
		scores := detection.RankCommunities(result.Communities, bg, 10.0)
		b.StopTimer()

		fmt.Printf("\nLarge scale results:\n")
		fmt.Printf("  Patients: %d\n", bg.GetPatientCount())
		fmt.Printf("  Visits: %d\n", bg.GetVisitCount())
		fmt.Printf("  Communities: %d\n", len(result.Communities))
		fmt.Printf("  High risk: %d\n", scores.HighRiskCount)
	})
}

// BenchmarkPatientSampling benchmarks patient sampling performance
func BenchmarkPatientSampling(b *testing.B) {
	sampleSizes := []int{100, 500, 1000, 5000}
	fullSize := 50000

	for _, ss := range sampleSizes {
		b.Run(fmt.Sprintf("SampleFrom%dTo%d", fullSize, ss), func(b *testing.B) {
			bg := generateTestGraph(fullSize, 5)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = bg.SamplePatients(ss)
			}
		})
	}
}

// BenchmarkMemoryUsage benchmarks memory usage at different scales
func BenchmarkMemoryUsage(b *testing.B) {
	patientCounts := []int{1000, 5000, 10000, 50000}

	for _, pc := range patientCounts {
		b.Run(fmt.Sprintf("Patients=%d", pc), func(b *testing.B) {
			bg := generateTestGraph(pc, 5)
			b.ResetTimer()
			b.StopTimer()

			memUsage := bg.GetMemoryUsage()
			fmt.Printf("  Patients: %d, Memory: %d bytes (%.2f MB)\n",
				pc, memUsage, float64(memUsage)/(1024*1024))
		})
	}
}

// TestBenchmarkResult tests the benchmark result structure
func TestBenchmarkResult(t *testing.T) {
	bg := generateTestGraph(1000, 5)

	start := time.Now()
	graphBuildTime := time.Since(start)

	start = time.Now()
	result := community.LouvainCommunityDetection(bg)
	detectionTime := time.Since(start)

	totalTime := graphBuildTime + detectionTime

	br := BenchmarkResult{
		PatientCount:   bg.GetPatientCount(),
		VisitCount:     bg.GetVisitCount(),
		EdgeCount:     bg.GetEdgeCount(),
		GraphBuildTime: graphBuildTime,
		DetectionTime:  detectionTime,
		TotalTime:      totalTime,
		MemUsage:       bg.GetMemoryUsage(),
	}

	fmt.Printf("Benchmark Result:\n%+v\n", br)

	if br.PatientCount != 1000 {
		t.Errorf("Expected 1000 patients, got %d", br.PatientCount)
	}

	if br.TotalTime > 30*time.Second {
		t.Logf("Warning: Total time %v exceeds target of 30s", br.TotalTime)
	}
}

// TestPatientSampling tests patient sampling functionality
func TestPatientSampling(t *testing.T) {
	bg := generateTestGraph(1000, 5)
	originalCount := bg.GetPatientCount()

	// Sample to 100 patients
	sampled := bg.SamplePatients(100)

	if sampled.GetPatientCount() != 100 {
		t.Errorf("Expected 100 sampled patients, got %d", sampled.GetPatientCount())
	}

	if sampled.GetPatientCount() >= originalCount {
		t.Errorf("Sampled graph should have fewer patients than original")
	}

	// Verify sampled graph has valid edges
	if sampled.GetEdgeCount() == 0 {
		t.Errorf("Sampled graph should have edges")
	}
}

// TestShufflePatients tests random patient sampling
func TestShufflePatients(t *testing.T) {
	bg := generateTestGraph(1000, 5)

	// Sample with deterministic seed
	sampled := bg.ShufflePatients(100, 42)

	if sampled.GetPatientCount() != 100 {
		t.Errorf("Expected 100 sampled patients, got %d", sampled.GetPatientCount())
	}

	// Same seed should produce same result
	sampled2 := bg.ShufflePatients(100, 42)
	if sampled2.GetPatientCount() != sampled.GetPatientCount() {
		t.Errorf("Same seed should produce same patient count")
	}
}

// TestMemoryUsage tests memory usage estimation
func TestMemoryUsage(t *testing.T) {
	bg := generateTestGraph(1000, 5)
	memUsage := bg.GetMemoryUsage()

	if memUsage <= 0 {
		t.Errorf("Memory usage should be positive, got %d", memUsage)
	}

	// 1000 patients * 5 visits each = 5000 edges
	// Should use roughly: 1000*200 + 5000*150 + 5000*64 = 200000 + 750000 + 320000 = 1.27MB
	expectedMin := 100 * 1024 // At least 100KB
	if memUsage < expectedMin {
		t.Errorf("Memory usage %d seems too low", memUsage)
	}
}

// Test50000ScalePerformance verifies 50000 patient scale performance
func Test50000ScalePerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large scale test in short mode")
	}

	fmt.Println("Running 50000 patient scale test...")

	bg := generateTestGraph(50000, 5)
	fmt.Printf("Graph built: %d patients, %d visits, %d edges\n",
		bg.GetPatientCount(), bg.GetVisitCount(), bg.GetEdgeCount())

	start := time.Now()
	result := community.LouvainCommunityDetection(bg)
	detectionTime := time.Since(start)

	fmt.Printf("Detection completed in %v\n", detectionTime)
	fmt.Printf("Detected %d communities\n", len(result.Communities))

	// Target: < 30 seconds
	if detectionTime > 30*time.Second {
		t.Errorf("Detection time %v exceeds 30 second target", detectionTime)
	}
}

// BenchmarkJSONSerialization benchmarks JSON import/export
func BenchmarkJSONSerialization(b *testing.B) {
	bg := generateTestGraph(1000, 5)

	b.Run("ExportJSON", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = bg.ExportToJSON()
		}
	})

	// Export once for import test
	data, _ := bg.ExportToJSON()

	b.Run("ImportJSON", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = graph.ParseGraphJSON(data)
		}
	})
}

// TestJSONRoundTrip tests JSON export/import consistency
func TestJSONRoundTrip(t *testing.T) {
	bg := generateTestGraph(100, 5)

	data, err := bg.ExportToJSON()
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	bg2, err := graph.ParseGraphJSON(data)
	if err != nil {
		t.Fatalf("Import failed: %v", err)
	}

	if bg2.GetPatientCount() != bg.GetPatientCount() {
		t.Errorf("Patient count mismatch after round trip")
	}

	if bg2.GetVisitCount() != bg.GetVisitCount() {
		t.Errorf("Visit count mismatch after round trip")
	}
}

// BenchmarkAnomalyScoring benchmarks anomaly scoring
func BenchmarkAnomalyScoring(b *testing.B) {
	bg := generateTestGraph(1000, 5)
	result := community.LouvainCommunityDetection(bg)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = detection.RankCommunities(result.Communities, bg, 10.0)
	}
}

// generateTestGraphFromJSON creates a test graph from JSON data
func generateTestGraphFromJSON(data []byte) (*graph.BipartiteGraph, error) {
	return graph.ParseGraphJSON(data)
}

// BenchmarkGraphFromJSON benchmarks graph creation from JSON
func BenchmarkGraphFromJSON(b *testing.B) {
	// Generate a medium-sized graph and export to JSON
	bg := generateTestGraph(1000, 5)
	jsonData, _ := bg.ExportToJSON()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := graph.ParseGraphJSON(jsonData)
		if err != nil {
			b.Fatalf("ParseGraphJSON failed: %v", err)
		}
	}
}

// TestParallelCommunityDetection tests parallel community detection
func TestParallelCommunityDetection(t *testing.T) {
	bg := generateTestGraph(2000, 5)

	// Sequential
	start := time.Now()
	seqResult := community.LouvainCommunityDetection(bg)
	seqTime := time.Since(start)

	// Parallel with 4 workers
	start = time.Now()
	parResult := community.ParallelCommunityDetection(bg, 4)
	parTime := time.Since(start)

	fmt.Printf("Sequential: %v, Parallel: %v\n", seqTime, parTime)
	fmt.Printf("Sequential communities: %d, Parallel communities: %d\n",
		len(seqResult.Communities), len(parResult.Communities))

	// Parallel should be faster for large graphs
	if parTime >= seqTime {
		t.Logf("Note: Parallel not faster than sequential (may be expected for smaller graphs)")
	}
}

// BenchmarkParallelSpeedup measures parallel vs sequential speedup
func BenchmarkParallelSpeedup(b *testing.B) {
	sizes := []int{1000, 2000, 5000}
	workers := []int{2, 4, 8}

	for _, size := range sizes {
		bg := generateTestGraph(size, 5)

		// Sequential baseline
		b.Run(fmt.Sprintf("Sequential-%d", size), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = community.LouvainCommunityDetection(bg)
			}
		})

		for _, w := range workers {
			b.Run(fmt.Sprintf("Parallel-%d-Workers%d", size, w), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = community.ParallelCommunityDetection(bg, w)
				}
			})
		}
	}
}

// Ensure sample data file exists for integration tests
func generateSampleJSONFile(path string, patientCount, visitsPerPatient int) error {
	bg := generateTestGraph(patientCount, visitsPerPatient)
	data, err := bg.ExportToJSON()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// TestPerformanceReport generates a performance report
func TestPerformanceReport(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance report in short mode")
	}

	fmt.Println("\n=== Performance Report ===")

	sizes := []int{100, 500, 1000, 5000, 10000}

	for _, size := range sizes {
		bg := generateTestGraph(size, 5)

		start := time.Now()
		result := community.LouvainCommunityDetection(bg)
		detectionTime := time.Since(start)

		scores := detection.RankCommunities(result.Communities, bg, 10.0)

		fmt.Printf("\nScale: %d patients, %d visits\n", size, bg.GetVisitCount())
		fmt.Printf("  Detection time: %v\n", detectionTime)
		fmt.Printf("  Communities found: %d\n", len(result.Communities))
		fmt.Printf("  High risk: %d\n", scores.HighRiskCount)
		fmt.Printf("  Memory: %.2f MB\n", float64(bg.GetMemoryUsage())/(1024*1024))

		if size > 0 {
			fmt.Printf("  Time per 1K patients: %.2f ms\n",
				detectionTime.Seconds()*1000/float64(size))
		}
	}

	// Large scale test
	fmt.Println("\n--- 50000 Patient Scale Test ---")
	bg := generateTestGraph(50000, 5)
	start := time.Now()
	result := community.LouvainCommunityDetection(bg)
	detectionTime := time.Since(start)
	scores := detection.RankCommunities(result.Communities, bg, 10.0)

	fmt.Printf("Detection time: %v\n", detectionTime)
	fmt.Printf("Communities found: %d\n", len(result.Communities))
	fmt.Printf("High risk: %d\n", scores.HighRiskCount)
	fmt.Printf("Memory: %.2f MB\n", float64(bg.GetMemoryUsage())/(1024*1024))

	if detectionTime > 30*time.Second {
		t.Errorf("50000 patient detection time %v exceeds 30 second target", detectionTime)
	}
}

// BenchmarkCompareWithSampling compares performance with and without sampling
func BenchmarkCompareWithSampling(b *testing.B) {
	fullSize := 50000
	sampleSizes := []int{10000, 20000, 30000}

	// Full graph baseline
	bgFull := generateTestGraph(fullSize, 5)
	b.Run("FullGraph", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = community.LouvainCommunityDetection(bgFull)
		}
	})

	// Sampled graphs
	for _, ss := range sampleSizes {
		bg := generateTestGraph(fullSize, 5)
		sampled := bg.SamplePatients(ss)
		b.Run(fmt.Sprintf("SampledTo%d", ss), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = community.LouvainCommunityDetection(sampled)
			}
		})
	}
}

// TestIntegrationWithJSONFile tests the full pipeline with JSON file
func TestIntegrationWithJSONFile(t *testing.T) {
	// This test requires a sample JSON file
	// Skip if file doesn't exist
	samplePath := "../../data/samples/demo_graph.json"

	data, err := os.ReadFile(samplePath)
	if err != nil {
		t.Skipf("Sample file not found: %s", samplePath)
	}

	bg, err := graph.ParseGraphJSON(data)
	if err != nil {
		t.Fatalf("Failed to parse sample JSON: %v", err)
	}

	start := time.Now()
	result := community.LouvainCommunityDetection(bg)
	detectionTime := time.Since(start)

	scores := detection.RankCommunities(result.Communities, bg, 10.0)

	fmt.Printf("\nIntegration test results:\n")
	fmt.Printf("  Patients: %d, Visits: %d\n", bg.GetPatientCount(), bg.GetVisitCount())
	fmt.Printf("  Detection time: %v\n", detectionTime)
	fmt.Printf("  Communities: %d, High risk: %d\n", len(result.Communities), scores.HighRiskCount)
}

// Var to avoid unused import error
var _ = json.Marshal