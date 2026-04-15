package community

import (
	"testing"

	"mpi-ring-detector/graph"
)

func TestLouvainCommunityDetection(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	// Create a simple community of 3 patients sharing 2 visits
	for i := 1; i <= 3; i++ {
		patient := &graph.PatientNode{
			ID:   "P00" + string(rune('0'+i)),
			Name: "患者" + string(rune('0'+i)),
		}
		bg.AddPatientNode(patient)
	}

	// Add visits shared by multiple patients
	for i := 1; i <= 2; i++ {
		visit := &graph.VisitNode{
			ID:        "V00" + string(rune('0'+i)),
			PatientID: "P001",
			VisitDate: "2024-01-01",
			Dept:      "内科",
		}
		bg.AddVisitNode(visit)
	}

	// Connect all patients to shared visits
	bg.AddPatientVisitEdge("P001", "V001")
	bg.AddPatientVisitEdge("P002", "V001")
	bg.AddPatientVisitEdge("P003", "V001")
	bg.AddPatientVisitEdge("P001", "V002")
	bg.AddPatientVisitEdge("P002", "V002")
	bg.AddPatientVisitEdge("P003", "V002")

	result := LouvainCommunityDetection(bg)

	if result == nil {
		t.Fatal("LouvainCommunityDetection returned nil")
	}

	if result.TotalNodes != 5 {
		t.Errorf("Expected 5 total nodes, got %d", result.TotalNodes)
	}

	if len(result.Communities) == 0 {
		t.Error("Expected at least one community")
	}

	t.Logf("Detected %d communities with modularity %.4f", len(result.Communities), result.Modularity)
}

func TestLouvainCommunityDetectionEmptyGraph(t *testing.T) {
	bg := graph.NewBipartiteGraph()
	result := LouvainCommunityDetection(bg)

	if result == nil {
		t.Fatal("LouvainCommunityDetection returned nil for empty graph")
	}

	if result.TotalNodes != 0 {
		t.Errorf("Expected 0 nodes for empty graph, got %d", result.TotalNodes)
	}

	if len(result.Communities) != 0 {
		t.Errorf("Expected 0 communities for empty graph, got %d", len(result.Communities))
	}
}

func TestFilterPatientCommunities(t *testing.T) {
	communities := []Community{
		{ID: 0, PatientIDs: []string{"P001", "P002"}, VisitIDs: []string{"V001"}},
		{ID: 1, PatientIDs: []string{}, VisitIDs: []string{"V002"}},
		{ID: 2, PatientIDs: []string{"P003"}, VisitIDs: []string{"V003"}},
	}

	filtered := FilterPatientCommunities(communities)

	if len(filtered) != 2 {
		t.Errorf("Expected 2 communities with patients, got %d", len(filtered))
	}

	for _, comm := range filtered {
		if len(comm.PatientIDs) == 0 {
			t.Error("Filtered community has no patients")
		}
	}
}

func TestGetPatientCommunities(t *testing.T) {
	communities := []Community{
		{ID: 0, PatientIDs: []string{"P001", "P002"}, VisitIDs: []string{"V001"}},  // 2 patients - suspicious
		{ID: 1, PatientIDs: []string{"P003"}, VisitIDs: []string{"V002"}},            // 1 patient - not suspicious
		{ID: 2, PatientIDs: []string{"P004", "P005", "P006"}, VisitIDs: []string{"V003"}}, // 3 patients - suspicious
	}

	suspicious := GetPatientCommunities(communities)

	if len(suspicious) != 2 {
		t.Errorf("Expected 2 suspicious communities, got %d", len(suspicious))
	}

	for _, comm := range suspicious {
		if len(comm.PatientIDs) < 2 {
			t.Errorf("Community %d has less than 2 patients, not suspicious", comm.ID)
		}
	}
}

func TestSortCommunitiesBySize(t *testing.T) {
	communities := []Community{
		{ID: 0, Size: 5},
		{ID: 1, Size: 10},
		{ID: 2, Size: 3},
	}

	sorted := SortCommunitiesBySize(communities)

	if sorted[0].Size != 10 {
		t.Errorf("Expected largest community first, got size %d", sorted[0].Size)
	}
	if sorted[2].Size != 3 {
		t.Errorf("Expected smallest community last, got size %d", sorted[2].Size)
	}
}

func TestSortCommunitiesByModularity(t *testing.T) {
	communities := []Community{
		{ID: 0, Modularity: 0.3},
		{ID: 1, Modularity: 0.7},
		{ID: 2, Modularity: 0.5},
	}

	sorted := SortCommunitiesByModularity(communities)

	if sorted[0].Modularity != 0.7 {
		t.Errorf("Expected highest modularity first, got %.2f", sorted[0].Modularity)
	}
	if sorted[2].Modularity != 0.3 {
		t.Errorf("Expected lowest modularity last, got %.2f", sorted[2].Modularity)
	}
}

func TestGetCommunityStats(t *testing.T) {
	comm := Community{
		ID:           0,
		PatientIDs:   []string{"P001", "P002"},
		VisitIDs:     []string{"V001", "V002", "V003"},
		Modularity:   0.5,
	}

	bg := graph.NewBipartiteGraph()

	stats := GetCommunityStats(comm, bg)

	if stats.PatientCount != 2 {
		t.Errorf("Expected 2 patients, got %d", stats.PatientCount)
	}
	if stats.VisitCount != 3 {
		t.Errorf("Expected 3 visits, got %d", stats.VisitCount)
	}
	if stats.TotalNodes != 5 {
		t.Errorf("Expected 5 total nodes, got %d", stats.TotalNodes)
	}
	if stats.AvgVisitsPerPatient != 1.5 {
		t.Errorf("Expected 1.5 avg visits per patient, got %.2f", stats.AvgVisitsPerPatient)
	}
}

func TestNewLouvainGraph(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	// Add patients
	for i := 1; i <= 3; i++ {
		patient := &graph.PatientNode{
			ID:   "P00" + string(rune('0'+i)),
			Name: "患者" + string(rune('0'+i)),
		}
		bg.AddPatientNode(patient)
	}

	// Add visits
	for i := 1; i <= 2; i++ {
		visit := &graph.VisitNode{
			ID:        "V00" + string(rune('0'+i)),
			PatientID: "P001",
			VisitDate: "2024-01-01",
			Dept:      "内科",
		}
		bg.AddVisitNode(visit)
	}

	// Add edges
	bg.AddPatientVisitEdge("P001", "V001")
	bg.AddPatientVisitEdge("P002", "V001")
	bg.AddPatientVisitEdge("P001", "V002")
	bg.AddPatientVisitEdge("P003", "V002")

	lg := newLouvainGraph(bg)

	if len(lg.nodes) != 5 {
		t.Errorf("Expected 5 nodes in louvain graph, got %d", len(lg.nodes))
	}

	if lg.totalWeight() != 4 {
		t.Errorf("Expected total weight 4, got %.0f", lg.totalWeight())
	}
}

func TestParallelCommunityDetection(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	// Create a simple test graph
	for i := 1; i <= 5; i++ {
		patient := &graph.PatientNode{
			ID:   "P" + string(rune('0'+i)),
			Name: "患者" + string(rune('0'+i)),
		}
		bg.AddPatientNode(patient)
	}

	for i := 1; i <= 3; i++ {
		visit := &graph.VisitNode{
			ID:        "V" + string(rune('0'+i)),
			PatientID: "P1",
			VisitDate: "2024-01-01",
			Dept:      "内科",
		}
		bg.AddVisitNode(visit)
	}

	// Connect patients to visits forming a connected community
	bg.AddPatientVisitEdge("P1", "V1")
	bg.AddPatientVisitEdge("P2", "V1")
	bg.AddPatientVisitEdge("P3", "V1")
	bg.AddPatientVisitEdge("P4", "V2")
	bg.AddPatientVisitEdge("P5", "V2")
	bg.AddPatientVisitEdge("P3", "V3")
	bg.AddPatientVisitEdge("P5", "V3")

	result := ParallelCommunityDetection(bg, 2)

	if result == nil {
		t.Fatal("ParallelCommunityDetection returned nil")
	}

	t.Logf("Parallel detection found %d communities", len(result.Communities))
}

func TestShuffleNodes(t *testing.T) {
	nodes := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	original := make([]int, len(nodes))
	copy(original, nodes)

	shuffleNodes(nodes)

	// Check that all elements are still present
	countMap := make(map[int]int)
	for _, n := range nodes {
		countMap[n]++
	}
	for i := 0; i < 10; i++ {
		if countMap[i] != 1 {
			t.Errorf("Shuffle lost or duplicated element %d", i)
		}
	}
}
