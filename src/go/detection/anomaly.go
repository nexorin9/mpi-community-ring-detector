package detection

import (
	"fmt"
	"sort"
	"strings"

	"mpi-ring-detector/community"
	"mpi-ring-detector/config"
	"mpi-ring-detector/graph"
)

// SuspiciousEdge represents a suspicious connection between patients
type SuspiciousEdge struct {
	Source      string `json:"source"`
	Target      string `json:"target"`
	Type        string `json:"type"`
	Pattern     string `json:"pattern"`
	VisitCard   string `json:"visit_card,omitempty"`
	IDCard      string `json:"id_card,omitempty"`
	Address     string `json:"address,omitempty"`
	Description string `json:"description"`
}

// CommunityScore represents a community's anomaly score
type CommunityScore struct {
	CommunityID   int               `json:"community_id"`
	Score         float64           `json:"score"`
	HighRiskEdges int               `json:"high_risk_edges"`
	VisitOverlap  int               `json:"visit_overlap"`
	AddressOverlap int              `json:"address_overlap"`
	PatientCount  int               `json:"patient_count"`
	PatternTypes  []string          `json:"pattern_types"`
	Edges         []SuspiciousEdge  `json:"edges"`
}

// DetectionResult contains the complete detection results
type DetectionResult struct {
	Communities   []CommunityScore `json:"communities"`
	TotalScanned  int              `json:"total_scanned"`
	HighRiskCount int             `json:"high_risk_count"`
}

// FindSuspiciousEdges detects suspicious edges within a community
func FindSuspiciousEdges(comm *community.Community, bg *graph.BipartiteGraph) []SuspiciousEdge {
	suspiciousEdges := make([]SuspiciousEdge, 0)

	if len(comm.PatientIDs) < 2 {
		return suspiciousEdges
	}

	// Build patient ID to node map
	patientMap := make(map[string]*graph.PatientNode)
	for _, pid := range comm.PatientIDs {
		if patient, ok := bg.GetPatientNode(pid); ok {
			patientMap[pid] = patient
		}
	}

	// Build visit ID to patient IDs map (who visited same visit)
	visitToPatients := make(map[string][]string)
	for _, vid := range comm.VisitIDs {
		if visit, ok := bg.GetVisitNode(vid); ok {
			visitToPatients[vid] = append(visitToPatients[vid], visit.PatientID)
		}
	}

	// Track visited pairs to avoid duplicates
	visitedPairs := make(map[string]bool)

	// Check for shared visit card
	visitCardToPatients := make(map[string][]string)
	for pid, patient := range patientMap {
		if patient.VisitCard != "" {
			visitCardToPatients[patient.VisitCard] = append(visitCardToPatients[patient.VisitCard], pid)
		}
	}

	for vc, patients := range visitCardToPatients {
		if len(patients) < 2 {
			continue
		}
		for i := 0; i < len(patients); i++ {
			for j := i + 1; j < len(patients); j++ {
				pairKey := fmt.Sprintf("%s-%s", patients[i], patients[j])
				if visitedPairs[pairKey] {
					continue
				}
				visitedPairs[pairKey] = true

				edge := SuspiciousEdge{
					Source:      patients[i],
					Target:      patients[j],
					Type:        "shared_visit_card",
					Pattern:     GetPatternType("shared_visit_card"),
					VisitCard:   vc,
					Description: fmt.Sprintf("共用就诊卡 %s", vc),
				}
				suspiciousEdges = append(suspiciousEdges, edge)
			}
		}
	}

	// Check for same ID card
	idCardToPatients := make(map[string][]string)
	for pid, patient := range patientMap {
		if patient.IDCard != "" {
			idCardToPatients[patient.IDCard] = append(idCardToPatients[patient.IDCard], pid)
		}
	}

	for idc, patients := range idCardToPatients {
		if len(patients) < 2 {
			continue
		}
		for i := 0; i < len(patients); i++ {
			for j := i + 1; j < len(patients); j++ {
				pairKey := fmt.Sprintf("%s-%s", patients[i], patients[j])
				if visitedPairs[pairKey] {
					continue
				}
				visitedPairs[pairKey] = true

				edge := SuspiciousEdge{
					Source:      patients[i],
					Target:      patients[j],
					Type:        "same_id_card",
					Pattern:     GetPatternType("same_id_card"),
					IDCard:      idc,
					Description: fmt.Sprintf("同身份证 %s", idc),
				}
				suspiciousEdges = append(suspiciousEdges, edge)
			}
		}
	}

	// Check for high address overlap
	addressToPatients := make(map[string][]string)
	for pid, patient := range patientMap {
		if patient.Address != "" {
			// Normalize address for comparison
			normalizedAddr := normalizeAddress(patient.Address)
			addressToPatients[normalizedAddr] = append(addressToPatients[normalizedAddr], pid)
		}
	}

	for addr, patients := range addressToPatients {
		if len(patients) < 2 {
			continue
		}
		for i := 0; i < len(patients); i++ {
			for j := i + 1; j < len(patients); j++ {
				pairKey := fmt.Sprintf("%s-%s", patients[i], patients[j])
				if visitedPairs[pairKey] {
					continue
				}
				visitedPairs[pairKey] = true

				edge := SuspiciousEdge{
					Source:      patients[i],
					Target:      patients[j],
					Type:        "high_address_overlap",
					Pattern:     GetPatternType("high_address_overlap"),
					Address:     addr,
					Description: fmt.Sprintf("高危地址重合: %s", addr),
				}
				suspiciousEdges = append(suspiciousEdges, edge)
			}
		}
	}

	return suspiciousEdges
}

// normalizeAddress normalizes an address string for comparison
func normalizeAddress(addr string) string {
	// Convert to lowercase and remove spaces
	addr = strings.ToLower(addr)
	addr = strings.ReplaceAll(addr, " ", "")
	addr = strings.ReplaceAll(addr, "\t", "")
	return addr
}

// ScoreCommunity calculates the anomaly score for a community
func ScoreCommunity(comm *community.Community, bg *graph.BipartiteGraph) *CommunityScore {
	edges := FindSuspiciousEdges(comm, bg)

	highRiskEdges := 0
	patternTypes := make([]string, 0)
	patternTypeSet := make(map[string]bool)

	for _, edge := range edges {
		if edge.Type == "shared_visit_card" || edge.Type == "same_id_card" {
			highRiskEdges++
		}
		if !patternTypeSet[edge.Type] {
			patternTypeSet[edge.Type] = true
			patternTypes = append(patternTypes, edge.Type)
		}
	}

	// Calculate visit overlap (patients sharing same visits)
	visitOverlap := 0
	visitToPatients := make(map[string][]string)
	for _, vid := range comm.VisitIDs {
		if visit, ok := bg.GetVisitNode(vid); ok {
			visitToPatients[vid] = append(visitToPatients[vid], visit.PatientID)
		}
	}
	for _, patients := range visitToPatients {
		if len(patients) > 1 {
			visitOverlap += len(patients) - 1
		}
	}

	// Calculate address overlap count
	addressOverlap := 0
	addressToPatients := make(map[string][]string)
	for _, pid := range comm.PatientIDs {
		if patient, ok := bg.GetPatientNode(pid); ok && patient.Address != "" {
			normalizedAddr := normalizeAddress(patient.Address)
			addressToPatients[normalizedAddr] = append(addressToPatients[normalizedAddr], pid)
		}
	}
	for _, patients := range addressToPatients {
		if len(patients) > 1 {
			addressOverlap += len(patients) - 1
		}
	}

	// Calculate score using configurable weights
	cfg := config.Get()
	weights := cfg.Detection.Weights
	score := float64(highRiskEdges)*weights.HighRiskEdge + float64(visitOverlap)*weights.VisitOverlap + float64(addressOverlap)*weights.AddressOverlap

	return &CommunityScore{
		CommunityID:    comm.ID,
		Score:          score,
		HighRiskEdges:  highRiskEdges,
		VisitOverlap:   visitOverlap,
		AddressOverlap: addressOverlap,
		PatientCount:   len(comm.PatientIDs),
		PatternTypes:   patternTypes,
		Edges:          edges,
	}
}

// RankCommunities ranks communities by anomaly score
func RankCommunities(communities []community.Community, bg *graph.BipartiteGraph, threshold float64) *DetectionResult {
	scores := make([]CommunityScore, 0)

	for i := range communities {
		comm := &communities[i]
		if len(comm.PatientIDs) < 2 {
			continue // Skip single-patient communities
		}
		score := ScoreCommunity(comm, bg)
		if score.Score > 0 {
			scores = append(scores, *score)
		}
	}

	// Sort by score descending
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	// Filter by threshold if set
	highRiskCount := 0
	for _, s := range scores {
		if s.Score >= threshold {
			highRiskCount++
		}
	}

	return &DetectionResult{
		Communities:   scores,
		TotalScanned:  len(communities),
		HighRiskCount: highRiskCount,
	}
}

// GetPatternType returns the human-readable pattern type label
func GetPatternType(edgeType string) string {
	switch edgeType {
	case "shared_visit_card":
		return "共用就诊卡"
	case "same_id_card":
		return "同身份证"
	case "high_address_overlap":
		return "高地址重合"
	case "patient_visit":
		return "正常就诊"
	default:
		return "未知类型"
	}
}

// FindCommunitiesWithSuspiciousEdges finds all communities that have suspicious edges
func FindCommunitiesWithSuspiciousEdges(communities []community.Community, bg *graph.BipartiteGraph) []CommunityScore {
	scores := make([]CommunityScore, 0)

	for i := range communities {
		comm := &communities[i]
		edges := FindSuspiciousEdges(comm, bg)
		if len(edges) > 0 {
			score := ScoreCommunity(comm, bg)
			scores = append(scores, *score)
		}
	}

	return scores
}