package graph

import (
	"testing"
)

func TestNewBipartiteGraph(t *testing.T) {
	bg := NewBipartiteGraph()
	if bg == nil {
		t.Fatal("NewBipartiteGraph returned nil")
	}
	if bg.Graph == nil {
		t.Error("Graph is nil")
	}
	if bg.PatientNodes == nil {
		t.Error("PatientNodes map is nil")
	}
	if bg.VisitNodes == nil {
		t.Error("VisitNodes map is nil")
	}
}

func TestAddPatientNode(t *testing.T) {
	bg := NewBipartiteGraph()

	patient := &PatientNode{
		ID:        "P001",
		Name:      "张三",
		IDCard:    "110101199001011234",
		VisitCard: "VC001",
		Address:   "北京市朝阳区某街道",
	}

	err := bg.AddPatientNode(patient)
	if err != nil {
		t.Fatalf("AddPatientNode failed: %v", err)
	}

	if bg.GetPatientCount() != 1 {
		t.Errorf("Expected patient count 1, got %d", bg.GetPatientCount())
	}

	// Test duplicate patient
	err = bg.AddPatientNode(patient)
	if err == nil {
		t.Error("Expected error for duplicate patient, got nil")
	}
}

func TestAddVisitNode(t *testing.T) {
	bg := NewBipartiteGraph()

	visit := &VisitNode{
		ID:        "V001",
		PatientID: "P001",
		VisitDate: "2024-01-01",
		Dept:      "内科",
		VisitType: "门诊",
	}

	err := bg.AddVisitNode(visit)
	if err != nil {
		t.Fatalf("AddVisitNode failed: %v", err)
	}

	if bg.GetVisitCount() != 1 {
		t.Errorf("Expected visit count 1, got %d", bg.GetVisitCount())
	}
}

func TestAddPatientVisitEdge(t *testing.T) {
	bg := NewBipartiteGraph()

	patient := &PatientNode{ID: "P001", Name: "张三"}
	visit := &VisitNode{ID: "V001", PatientID: "P001"}

	bg.AddPatientNode(patient)
	bg.AddVisitNode(visit)

	err := bg.AddPatientVisitEdge("P001", "V001")
	if err != nil {
		t.Fatalf("AddPatientVisitEdge failed: %v", err)
	}

	if bg.GetEdgeCount() != 1 {
		t.Errorf("Expected edge count 1, got %d", bg.GetEdgeCount())
	}
}

func TestCalculateStats(t *testing.T) {
	bg := NewBipartiteGraph()

	// Add 3 patients
	for i := 1; i <= 3; i++ {
		patient := &PatientNode{
			ID:   "P00" + string(rune('0'+i)),
			Name: "患者" + string(rune('0'+i)),
		}
		bg.AddPatientNode(patient)
	}

	// Add 5 visits
	for i := 1; i <= 5; i++ {
		visit := &VisitNode{
			ID:        "V00" + string(rune('0'+i)),
			PatientID: "P001",
			VisitDate: "2024-01-01",
			Dept:      "内科",
		}
		bg.AddVisitNode(visit)
		bg.AddPatientVisitEdge("P001", visit.ID)
	}

	stats := bg.CalculateStats()

	if stats.PatientCount != 3 {
		t.Errorf("Expected PatientCount 3, got %d", stats.PatientCount)
	}
	if stats.VisitCount != 5 {
		t.Errorf("Expected VisitCount 5, got %d", stats.VisitCount)
	}
	if stats.TotalNodes != 8 {
		t.Errorf("Expected TotalNodes 8, got %d", stats.TotalNodes)
	}
	if stats.TotalEdges != 5 {
		t.Errorf("Expected TotalEdges 5, got %d", stats.TotalEdges)
	}
}

func TestGraphJSON(t *testing.T) {
	bg := NewBipartiteGraph()

	patient := &PatientNode{
		ID:        "P001",
		Name:      "张三",
		IDCard:    "110101199001011234",
		VisitCard: "VC001",
		Address:   "北京市朝阳区",
	}
	bg.AddPatientNode(patient)

	visit := &VisitNode{
		ID:        "V001",
		PatientID: "P001",
		VisitDate: "2024-01-01",
		Dept:      "内科",
	}
	bg.AddVisitNode(visit)
	bg.AddPatientVisitEdge("P001", "V001")

	// Test JSON export
	data, err := bg.ExportToJSON()
	if err != nil {
		t.Fatalf("ExportToJSON failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("ExportToJSON returned empty data")
	}

	// Test JSON parse
	bg2, err := ParseGraphJSON(data)
	if err != nil {
		t.Fatalf("ParseGraphJSON failed: %v", err)
	}

	if bg2.GetPatientCount() != 1 {
		t.Errorf("Expected 1 patient after parse, got %d", bg2.GetPatientCount())
	}
	if bg2.GetVisitCount() != 1 {
		t.Errorf("Expected 1 visit after parse, got %d", bg2.GetVisitCount())
	}
}
