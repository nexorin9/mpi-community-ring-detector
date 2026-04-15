package detection

import (
	"testing"

	"mpi-ring-detector/community"
	"mpi-ring-detector/graph"
)

func TestFindSuspiciousEdges(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	// Add test patients
	patients := []*graph.PatientNode{
		{ID: "p1", Name: "张三", VisitCard: "VC001", IDCard: "ID001", Address: "北京市朝阳区某街道1号"},
		{ID: "p2", Name: "李四", VisitCard: "VC001", IDCard: "ID002", Address: "北京市朝阳区某街道2号"},
		{ID: "p3", Name: "王五", VisitCard: "VC002", IDCard: "ID001", Address: "上海市浦东新区某路3号"},
		{ID: "p4", Name: "赵六", VisitCard: "VC003", IDCard: "ID004", Address: "北京市朝阳区某街道1号"},
	}
	for _, p := range patients {
		bg.AddPatientNode(p)
	}

	// Add test visits
	visits := []*graph.VisitNode{
		{ID: "v1", PatientID: "p1", VisitDate: "2024-01-01", Dept: "内科"},
		{ID: "v2", PatientID: "p2", VisitDate: "2024-01-02", Dept: "外科"},
		{ID: "v3", PatientID: "p3", VisitDate: "2024-01-03", Dept: "儿科"},
		{ID: "v4", PatientID: "p4", VisitDate: "2024-01-04", Dept: "骨科"},
	}
	for _, v := range visits {
		bg.AddVisitNode(v)
	}

	// Add patient-visit edges
	bg.AddPatientVisitEdge("p1", "v1")
	bg.AddPatientVisitEdge("p2", "v2")
	bg.AddPatientVisitEdge("p3", "v3")
	bg.AddPatientVisitEdge("p4", "v4")

	// Create test community with all patients
	testComm := &community.Community{
		ID:         0,
		PatientIDs: []string{"p1", "p2", "p3", "p4"},
		VisitIDs:   []string{"v1", "v2", "v3", "v4"},
	}

	edges := FindSuspiciousEdges(testComm, bg)

	// Should find shared visit card (p1-p2 share VC001)
	// Should find same ID card (p1-p3 share ID001)
	// Should find high address overlap (p1-p4 share same address)
	foundTypes := make(map[string]bool)
	for _, e := range edges {
		foundTypes[e.Type] = true
	}

	if !foundTypes["shared_visit_card"] {
		t.Error("Expected to find shared_visit_card edge")
	}
	if !foundTypes["same_id_card"] {
		t.Error("Expected to find same_id_card edge")
	}
	if !foundTypes["high_address_overlap"] {
		t.Error("Expected to find high_address_overlap edge")
	}
}

func TestScoreCommunity(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	// Add test patients with suspicious patterns
	patients := []*graph.PatientNode{
		{ID: "p1", VisitCard: "VC001", IDCard: "ID001", Address: "北京市朝阳区某街道1号"},
		{ID: "p2", VisitCard: "VC001", IDCard: "ID002", Address: "北京市朝阳区某街道2号"},
		{ID: "p3", VisitCard: "VC002", IDCard: "ID001", Address: "上海市浦东新区某路3号"},
		{ID: "p4", VisitCard: "VC003", IDCard: "ID004", Address: "北京市朝阳区某街道1号"},
	}
	for _, p := range patients {
		bg.AddPatientNode(p)
	}

	// Add visits
	visits := []*graph.VisitNode{
		{ID: "v1", PatientID: "p1"},
		{ID: "v2", PatientID: "p2"},
		{ID: "v3", PatientID: "p3"},
		{ID: "v4", PatientID: "p4"},
	}
	for _, v := range visits {
		bg.AddVisitNode(v)
	}

	bg.AddPatientVisitEdge("p1", "v1")
	bg.AddPatientVisitEdge("p2", "v2")
	bg.AddPatientVisitEdge("p3", "v3")
	bg.AddPatientVisitEdge("p4", "v4")

	// Test community
	testComm := &community.Community{
		ID:         0,
		PatientIDs: []string{"p1", "p2", "p3", "p4"},
		VisitIDs:   []string{"v1", "v2", "v3", "v4"},
	}

	score := ScoreCommunity(testComm, bg)

	// Expected: high_risk_edges=2 (shared_visit_card + same_id_card), visit_overlap=0, address_overlap=1
	// Score = 2*10 + 0*5 + 1*3 = 23
	if score.HighRiskEdges != 2 {
		t.Errorf("Expected HighRiskEdges=2, got %d", score.HighRiskEdges)
	}
	if score.Score != 23 {
		t.Errorf("Expected Score=23, got %.2f", score.Score)
	}
	if score.PatientCount != 4 {
		t.Errorf("Expected PatientCount=4, got %d", score.PatientCount)
	}
}

func TestRankCommunities(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	// Add patients
	patients := []*graph.PatientNode{
		{ID: "p1", VisitCard: "VC001"},
		{ID: "p2", VisitCard: "VC001"},
		{ID: "p3", VisitCard: "VC002"},
		{ID: "p4", VisitCard: "VC002"},
	}
	for _, p := range patients {
		bg.AddPatientNode(p)
	}

	// Add visits
	visits := []*graph.VisitNode{
		{ID: "v1", PatientID: "p1"},
		{ID: "v2", PatientID: "p2"},
		{ID: "v3", PatientID: "p3"},
		{ID: "v4", PatientID: "p4"},
	}
	for _, v := range visits {
		bg.AddVisitNode(v)
	}

	bg.AddPatientVisitEdge("p1", "v1")
	bg.AddPatientVisitEdge("p2", "v2")
	bg.AddPatientVisitEdge("p3", "v3")
	bg.AddPatientVisitEdge("p4", "v4")

	// Create communities
	communities := []community.Community{
		{
			ID:         0,
			PatientIDs: []string{"p1", "p2"},
			VisitIDs:   []string{"v1", "v2"},
		},
		{
			ID:         1,
			PatientIDs: []string{"p3", "p4"},
			VisitIDs:   []string{"v3", "v4"},
		},
	}

	result := RankCommunities(communities, bg, 5.0)

	if len(result.Communities) != 2 {
		t.Errorf("Expected 2 communities, got %d", len(result.Communities))
	}

	// First community (p1-p2) has shared visit card = high risk edge = score 10
	// Second community (p3-p4) has shared visit card = high risk edge = score 10
	// Both should have same score
	if len(result.Communities) >= 1 && result.Communities[0].Score != 10 {
		t.Errorf("Expected Score=10, got %.2f", result.Communities[0].Score)
	}
}

func TestGetPatternType(t *testing.T) {
	tests := []struct {
		edgeType string
		expected string
	}{
		{"shared_visit_card", "共用就诊卡"},
		{"same_id_card", "同身份证"},
		{"high_address_overlap", "高地址重合"},
		{"patient_visit", "正常就诊"},
		{"unknown", "未知类型"},
	}

	for _, test := range tests {
		result := GetPatternType(test.edgeType)
		if result != test.expected {
			t.Errorf("GetPatternType(%s): expected %s, got %s", test.edgeType, test.expected, result)
		}
	}
}

func TestFindSuspiciousEdgesEmptyCommunity(t *testing.T) {
	bg := graph.NewBipartiteGraph()

	testComm := &community.Community{
		ID:         0,
		PatientIDs: []string{"p1"}, // Only one patient
		VisitIDs:   []string{},
	}

	edges := FindSuspiciousEdges(testComm, bg)

	if len(edges) != 0 {
		t.Errorf("Expected 0 edges for single-patient community, got %d", len(edges))
	}
}

func TestNormalizeAddress(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"北京市朝阳区某街道1号", "北京市朝阳区某街道1号"},
		{"北京市 朝阳区 某街道 1号", "北京市朝阳区某街道1号"},
		{"  北京市朝阳区  ", "北京市朝阳区"},
	}

	for _, test := range tests {
		result := normalizeAddress(test.input)
		if result != test.expected {
			t.Errorf("normalizeAddress(%s): expected %s, got %s", test.input, test.expected, result)
		}
	}
}