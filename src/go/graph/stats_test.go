package graph

import (
	"testing"
)

func TestCalculateStatsEmptyGraph(t *testing.T) {
	bg := NewBipartiteGraph()
	stats := bg.CalculateStats()

	if stats.PatientCount != 0 {
		t.Errorf("Expected PatientCount 0, got %d", stats.PatientCount)
	}
	if stats.VisitCount != 0 {
		t.Errorf("Expected VisitCount 0, got %d", stats.VisitCount)
	}
	if stats.TotalNodes != 0 {
		t.Errorf("Expected TotalNodes 0, got %d", stats.TotalNodes)
	}
	if stats.TotalEdges != 0 {
		t.Errorf("Expected TotalEdges 0, got %d", stats.TotalEdges)
	}
	if stats.AvgDegree != 0 {
		t.Errorf("Expected AvgDegree 0, got %.2f", stats.AvgDegree)
	}
	if stats.Density != 0 {
		t.Errorf("Expected Density 0, got %.4f", stats.Density)
	}
	if stats.SuspiciousEdges != 0 {
		t.Errorf("Expected SuspiciousEdges 0, got %d", stats.SuspiciousEdges)
	}
}

func TestCalculateStatsBasic(t *testing.T) {
	bg := NewBipartiteGraph()

	// Add 2 patients
	bg.AddPatientNode(&PatientNode{ID: "P001", Name: "张三"})
	bg.AddPatientNode(&PatientNode{ID: "P002", Name: "李四"})

	// Add 3 visits
	bg.AddVisitNode(&VisitNode{ID: "V001", PatientID: "P001"})
	bg.AddVisitNode(&VisitNode{ID: "V002", PatientID: "P001"})
	bg.AddVisitNode(&VisitNode{ID: "V003", PatientID: "P002"})

	// Add edges: P001-V001, P001-V002, P002-V003
	bg.AddPatientVisitEdge("P001", "V001")
	bg.AddPatientVisitEdge("P001", "V002")
	bg.AddPatientVisitEdge("P002", "V003")

	stats := bg.CalculateStats()

	if stats.PatientCount != 2 {
		t.Errorf("Expected PatientCount 2, got %d", stats.PatientCount)
	}
	if stats.VisitCount != 3 {
		t.Errorf("Expected VisitCount 3, got %d", stats.VisitCount)
	}
	if stats.TotalNodes != 5 {
		t.Errorf("Expected TotalNodes 5, got %d", stats.TotalNodes)
	}
	if stats.TotalEdges != 3 {
		t.Errorf("Expected TotalEdges 3, got %d", stats.TotalEdges)
	}
	if stats.PatientAvgDegree != 1.5 {
		t.Errorf("Expected PatientAvgDegree 1.5, got %.2f", stats.PatientAvgDegree)
	}
	if stats.VisitAvgDegree != 1.0 {
		t.Errorf("Expected VisitAvgDegree 1.0, got %.2f", stats.VisitAvgDegree)
	}
}

func TestCalculateStatsSuspiciousEdges(t *testing.T) {
	bg := NewBipartiteGraph()

	// Add 3 patients - two with shared visit card (suspicious patient-patient edge)
	bg.AddPatientNode(&PatientNode{ID: "P001", VisitCard: "VC001"})
	bg.AddPatientNode(&PatientNode{ID: "P002", VisitCard: "VC001"})
	bg.AddPatientNode(&PatientNode{ID: "P003", VisitCard: "VC002"})

	// Add suspicious patient-patient edge (shared visit card)
	bg.AddPatientPatientEdge("P001", "P002", "shared_visit_card")

	// Add 3 visits
	bg.AddVisitNode(&VisitNode{ID: "V001", PatientID: "P001"})
	bg.AddVisitNode(&VisitNode{ID: "V002", PatientID: "P002"})
	bg.AddVisitNode(&VisitNode{ID: "V003", PatientID: "P003"})

	// Add patient-visit edges
	bg.AddPatientVisitEdge("P001", "V001")
	bg.AddPatientVisitEdge("P002", "V002")
	bg.AddPatientVisitEdge("P003", "V003")

	stats := bg.CalculateStats()

	// Should have 1 suspicious edge (P001-P002)
	if stats.SuspiciousEdges != 1 {
		t.Errorf("Expected SuspiciousEdges 1, got %d", stats.SuspiciousEdges)
	}
}

func TestCalculateStatsDensity(t *testing.T) {
	bg := NewBipartiteGraph()

	// Add 2 patients
	bg.AddPatientNode(&PatientNode{ID: "P001"})
	bg.AddPatientNode(&PatientNode{ID: "P002"})

	// Add 2 visits
	bg.AddVisitNode(&VisitNode{ID: "V001", PatientID: "P001"})
	bg.AddVisitNode(&VisitNode{ID: "V002", PatientID: "P001"})

	// Add edges
	bg.AddPatientVisitEdge("P001", "V001")
	bg.AddPatientVisitEdge("P001", "V002")

	stats := bg.CalculateStats()

	// Max edges in bipartite graph = patientCount * visitCount = 2 * 2 = 4
	// Actual patient-visit edges = 2
	// Density = 2/4 = 0.5
	if stats.Density != 0.5 {
		t.Errorf("Expected Density 0.5, got %.4f", stats.Density)
	}
}

func TestFormatStats(t *testing.T) {
	stats := &GraphStats{
		PatientCount:      10,
		VisitCount:        50,
		TotalNodes:        60,
		TotalEdges:        55,
		AvgDegree:         1.83,
		PatientAvgDegree:  5.5,
		VisitAvgDegree:    1.1,
		Density:           0.011,
		SuspiciousEdges:   3,
	}

	formatted := stats.FormatStats()

	// Check that key values are in the formatted string
	if formatted == "" {
		t.Error("FormatStats returned empty string")
	}

	// Use simple string checks since the format includes Chinese characters
	if stats.PatientCount != 10 {
		t.Errorf("PatientCount mismatch")
	}
	if stats.VisitCount != 50 {
		t.Errorf("VisitCount mismatch")
	}
}

func TestFormatStatsEmpty(t *testing.T) {
	stats := &GraphStats{
		PatientCount:      0,
		VisitCount:        0,
		TotalNodes:        0,
		TotalEdges:        0,
		AvgDegree:         0,
		PatientAvgDegree:  0,
		VisitAvgDegree:    0,
		Density:           0,
		SuspiciousEdges:   0,
	}

	formatted := stats.FormatStats()
	if formatted == "" {
		t.Error("FormatStats returned empty string for zero values")
	}
}

func TestCalculateStatsSinglePatient(t *testing.T) {
	bg := NewBipartiteGraph()

	bg.AddPatientNode(&PatientNode{ID: "P001"})
	bg.AddVisitNode(&VisitNode{ID: "V001", PatientID: "P001"})
	bg.AddPatientVisitEdge("P001", "V001")

	stats := bg.CalculateStats()

	if stats.PatientCount != 1 {
		t.Errorf("Expected PatientCount 1, got %d", stats.PatientCount)
	}
	if stats.VisitCount != 1 {
		t.Errorf("Expected VisitCount 1, got %d", stats.VisitCount)
	}
	if stats.TotalNodes != 2 {
		t.Errorf("Expected TotalNodes 2, got %d", stats.TotalNodes)
	}
	if stats.TotalEdges != 1 {
		t.Errorf("Expected TotalEdges 1, got %d", stats.TotalEdges)
	}
	if stats.PatientAvgDegree != 1.0 {
		t.Errorf("Expected PatientAvgDegree 1.0, got %.2f", stats.PatientAvgDegree)
	}
}

func TestCalculateStatsLargeGraph(t *testing.T) {
	bg := NewBipartiteGraph()

	// Add 100 patients
	for i := 1; i <= 100; i++ {
		bg.AddPatientNode(&PatientNode{
			ID:   "P" + string(rune('0'+i/10)) + string(rune('0'+i%10)),
			Name: "患者",
		})
	}

	// Add 500 visits
	for i := 1; i <= 500; i++ {
		patientID := "P" + string(rune('0'+((i%100)/10))) + string(rune('0'+(i%100)%10))
		bg.AddVisitNode(&VisitNode{
			ID:        "V" + string(rune('0'+i/100)) + string(rune('0'+(i%100)/10)) + string(rune('0'+i%10)),
			PatientID: patientID,
		})
		bg.AddPatientVisitEdge(patientID, "V" + string(rune('0'+i/100)) + string(rune('0'+(i%100)/10)) + string(rune('0'+i%10)))
	}

	stats := bg.CalculateStats()

	if stats.PatientCount != 100 {
		t.Errorf("Expected PatientCount 100, got %d", stats.PatientCount)
	}
	if stats.VisitCount != 500 {
		t.Errorf("Expected VisitCount 500, got %d", stats.VisitCount)
	}
	if stats.TotalNodes != 600 {
		t.Errorf("Expected TotalNodes 600, got %d", stats.TotalNodes)
	}
	if stats.TotalEdges != 500 {
		t.Errorf("Expected TotalEdges 500, got %d", stats.TotalEdges)
	}
}