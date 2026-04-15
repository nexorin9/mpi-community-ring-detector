package detection

import (
	"testing"

	"mpi-ring-detector/community"
	"mpi-ring-detector/graph"
)

func TestCalculateImpact(t *testing.T) {
	// Create a test bipartite graph
	bg := graph.NewBipartiteGraph()

	// Add patient nodes
	patients := []*graph.PatientNode{
		{ID: "P1", Name: "张三", IDCard: "110101199001011234", VisitCard: "VC001", Address: "北京市朝阳区"},
		{ID: "P2", Name: "李四", IDCard: "110101199001011234", VisitCard: "VC002", Address: "北京市海淀区"},
		{ID: "P3", Name: "王五", IDCard: "110101199002022345", VisitCard: "VC001", Address: "北京市朝阳区"},
	}
	for _, p := range patients {
		if err := bg.AddPatientNode(p); err != nil {
			t.Fatalf("Failed to add patient: %v", err)
		}
	}

	// Add visit nodes
	visits := []*graph.VisitNode{
		{ID: "V1", PatientID: "P1", VisitDate: "2024-01-01", Dept: "内科", VisitType: "门诊"},
		{ID: "V2", PatientID: "P1", VisitDate: "2024-01-15", Dept: "外科", VisitType: "门诊"},
		{ID: "V3", PatientID: "P2", VisitDate: "2024-01-10", Dept: "内科", VisitType: "门诊"},
		{ID: "V4", PatientID: "P3", VisitDate: "2024-01-05", Dept: "儿科", VisitType: "门诊"},
	}
	for _, v := range visits {
		if err := bg.AddVisitNode(v); err != nil {
			t.Fatalf("Failed to add visit: %v", err)
		}
	}

	// Add patient-visit edges
	edges := [][2]string{
		{"P1", "V1"}, {"P1", "V2"},
		{"P2", "V3"},
		{"P3", "V4"},
	}
	for _, e := range edges {
		if err := bg.AddPatientVisitEdge(e[0], e[1]); err != nil {
			t.Fatalf("Failed to add edge: %v", err)
		}
	}

	// Create a test community
	testComm := &community.Community{
		ID:         1,
		PatientIDs: []string{"P1", "P2", "P3"},
		VisitIDs:   []string{"V1", "V2", "V3", "V4"},
	}

	// Create test score
	testScore := &CommunityScore{
		CommunityID:   1,
		Score:         25.0,
		HighRiskEdges: 2,
		VisitOverlap:  1,
		AddressOverlap: 1,
		PatientCount:  3,
		PatternTypes:  []string{"shared_visit_card", "same_id_card"},
	}

	// Calculate impact
	report := CalculateImpact(testComm, bg, testScore)

	// Verify results
	if report.PatientCount != 3 {
		t.Errorf("Expected PatientCount=3, got %d", report.PatientCount)
	}
	if report.AffectedVisits != 4 {
		t.Errorf("Expected AffectedVisits=4, got %d", report.AffectedVisits)
	}
	if report.DeptCount != 3 {
		t.Errorf("Expected DeptCount=3 (内科, 外科, 儿科), got %d", report.DeptCount)
	}
	if report.HighRiskEdges != 2 {
		t.Errorf("Expected HighRiskEdges=2, got %d", report.HighRiskEdges)
	}
	if len(report.PatientDetails) != 3 {
		t.Errorf("Expected 3 patient details, got %d", len(report.PatientDetails))
	}
}

func TestGenerateImpactSummary(t *testing.T) {
	// Create a test bipartite graph
	bg := graph.NewBipartiteGraph()

	// Add patient nodes
	patients := []*graph.PatientNode{
		{ID: "P1", Name: "张三", IDCard: "110101199001011234", VisitCard: "VC001", Address: "北京市朝阳区"},
		{ID: "P2", Name: "李四", IDCard: "110101199001011234", VisitCard: "VC002", Address: "北京市海淀区"},
	}
	for _, p := range patients {
		if err := bg.AddPatientNode(p); err != nil {
			t.Fatalf("Failed to add patient: %v", err)
		}
	}

	// Add visit nodes
	visits := []*graph.VisitNode{
		{ID: "V1", PatientID: "P1", VisitDate: "2024-01-01", Dept: "内科", VisitType: "门诊"},
		{ID: "V2", PatientID: "P2", VisitDate: "2024-01-10", Dept: "内科", VisitType: "门诊"},
	}
	for _, v := range visits {
		if err := bg.AddVisitNode(v); err != nil {
			t.Fatalf("Failed to add visit: %v", err)
		}
	}

	// Add edges
	for _, e := range [][2]string{{"P1", "V1"}, {"P2", "V2"}} {
		if err := bg.AddPatientVisitEdge(e[0], e[1]); err != nil {
			t.Fatalf("Failed to add edge: %v", err)
		}
	}

	// Create test communities
	communities := []community.Community{
		{
			ID:         1,
			PatientIDs: []string{"P1", "P2"},
			VisitIDs:   []string{"V1", "V2"},
		},
		{
			ID:         2,
			PatientIDs: []string{"P1"}, // Single patient - should be skipped
			VisitIDs:   []string{"V1"},
		},
	}

	// Create test scores
	scores := []CommunityScore{
		{
			CommunityID:   1,
			Score:         20.0,
			HighRiskEdges: 1,
			PatientCount:  2,
			PatternTypes:  []string{"same_id_card"},
		},
		{
			CommunityID:   2,
			Score:         0.0, // No score - should be skipped
			PatientCount:  1,
		},
	}

	// Generate impact summary
	reports := GenerateImpactSummary(communities, bg, scores)

	// Should only have 1 report (community 1)
	if len(reports) != 1 {
		t.Errorf("Expected 1 impact report, got %d", len(reports))
	}

	if len(reports) > 0 {
		if reports[0].CommunityID != 1 {
			t.Errorf("Expected CommunityID=1, got %d", reports[0].CommunityID)
		}
	}
}

func TestFormatImpactTable(t *testing.T) {
	// Create a simple impact report
	reports := []*ImpactReport{
		{
			CommunityID:    1,
			Score:          25.0,
			PatientCount:   2,
			AffectedVisits: 4,
			DeptCount:      2,
			BillingTotal:   3200.0,
			HighRiskEdges:   2,
			PatternTypes:   []string{"共用就诊卡", "同身份证"},
			AffectedDepts:  []string{"内科", "外科"},
			PatientDetails: []PatientImpact{
				{
					PatientID:    "P1",
					Name:         "张三",
					VisitCount:   2,
					TotalBilling: 1600.0,
					RiskFactors:  []string{"共用就诊卡 VC001"},
				},
			},
		},
	}

	// Format the table
	table := FormatImpactTable(reports)

	// Verify table contains expected content
	if len(table) == 0 {
		t.Error("Expected non-empty table")
	}
}

func TestExportImpactReportsToJSON(t *testing.T) {
	reports := []*ImpactReport{
		{
			CommunityID:    1,
			Score:          25.0,
			PatientCount:   2,
			AffectedVisits: 4,
		},
	}

	jsonData, err := ExportImpactReportsToJSON(reports)
	if err != nil {
		t.Fatalf("Failed to export JSON: %v", err)
	}

	if len(jsonData) == 0 {
		t.Error("Expected non-empty JSON data")
	}
}

func TestExportImpactReportsToCSV(t *testing.T) {
	reports := []*ImpactReport{
		{
			CommunityID:    1,
			Score:          25.0,
			PatientCount:   2,
			AffectedVisits: 4,
			DeptCount:      2,
			BillingTotal:   3200.0,
			HighRiskEdges:  2,
			PatternTypes:   []string{"共用就诊卡", "同身份证"},
			AffectedDepts:  []string{"内科", "外科"},
		},
	}

	csvData, err := ExportImpactReportsToCSV(reports)
	if err != nil {
		t.Fatalf("Failed to export CSV: %v", err)
	}

	if len(csvData) == 0 {
		t.Error("Expected non-empty CSV data")
	}
}

func TestExportPatientImpactsToCSV(t *testing.T) {
	reports := []*ImpactReport{
		{
			CommunityID: 1,
			PatientDetails: []PatientImpact{
				{
					PatientID:    "P1",
					Name:         "张三",
					VisitCount:   2,
					TotalBilling: 1600.0,
					RiskFactors:  []string{"共用就诊卡 VC001"},
				},
			},
		},
	}

	csvData, err := ExportPatientImpactsToCSV(reports)
	if err != nil {
		t.Fatalf("Failed to export patient CSV: %v", err)
	}

	if len(csvData) == 0 {
		t.Error("Expected non-empty CSV data")
	}
}

func TestFormatImpactTableEmpty(t *testing.T) {
	reports := []*ImpactReport{}
	table := FormatImpactTable(reports)

	expected := "无可疑社区影响报告"
	if table != expected {
		t.Errorf("Expected '%s', got '%s'", expected, table)
	}
}
