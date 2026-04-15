package graph

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/graph"
)

// GraphStats contains statistical information about the graph
type GraphStats struct {
	PatientCount     int     `json:"patient_count"`
	VisitCount      int     `json:"visit_count"`
	TotalNodes      int     `json:"total_nodes"`
	TotalEdges      int     `json:"total_edges"`
	AvgDegree       float64 `json:"avg_degree"`
	PatientAvgDegree float64 `json:"patient_avg_degree"`
	VisitAvgDegree  float64 `json:"visit_avg_degree"`
	Density         float64 `json:"density"`
	SuspiciousEdges int     `json:"suspicious_edges"`
}

// CalculateStats computes statistical information about the graph
func (bg *BipartiteGraph) CalculateStats() *GraphStats {
	patientCount := bg.GetPatientCount()
	visitCount := bg.GetVisitCount()
	totalNodes := patientCount + visitCount
	totalEdges := bg.GetEdgeCount()

	// Calculate average degrees
	var patientDegreeSum, visitDegreeSum int
	for _, node := range bg.PatientNodes {
		degree := graph.Degree(bg.Graph, node)
		patientDegreeSum += int(degree)
	}
	for _, node := range bg.VisitNodes {
		degree := graph.Degree(bg.Graph, node)
		visitDegreeSum += int(degree)
	}

	var patientAvgDegree, visitAvgDegree, avgDegree float64
	if patientCount > 0 {
		patientAvgDegree = float64(patientDegreeSum) / float64(patientCount)
	}
	if visitCount > 0 {
		visitAvgDegree = float64(visitDegreeSum) / float64(visitCount)
	}
	if totalNodes > 0 {
		avgDegree = float64(patientDegreeSum+visitDegreeSum) / float64(totalNodes)
	}

	// Calculate density for bipartite graph
	// Max edges in bipartite graph = patientCount * visitCount
	maxEdges := float64(patientCount * visitCount)
	var density float64
	if maxEdges > 0 {
		// Only count patient-visit edges for density calculation
		patientVisitEdges := 0
		for _, edge := range bg.EdgeList {
			fromID := fmt.Sprintf("%v", edge.From().ID())
			toID := fmt.Sprintf("%v", edge.To().ID())
			if _, fromIsPatient := bg.PatientNodes[fromID]; fromIsPatient {
				if _, toIsVisit := bg.VisitNodes[toID]; toIsVisit {
					patientVisitEdges++
				}
			}
		}
		density = float64(patientVisitEdges) / maxEdges
	}

	// Count suspicious edges
	suspiciousEdges := 0
	for _, edge := range bg.EdgeList {
		fromID := fmt.Sprintf("%v", edge.From().ID())
		toID := fmt.Sprintf("%v", edge.To().ID())
		// Check if both ends are patient nodes (suspicious edges connect patients)
		if _, fromIsPatient := bg.PatientNodes[fromID]; fromIsPatient {
			if _, toIsPatient := bg.PatientNodes[toID]; toIsPatient {
				suspiciousEdges++
			}
		}
	}

	return &GraphStats{
		PatientCount:     patientCount,
		VisitCount:      visitCount,
		TotalNodes:      totalNodes,
		TotalEdges:      totalEdges,
		AvgDegree:       math.Round(avgDegree*100) / 100,
		PatientAvgDegree: math.Round(patientAvgDegree*100) / 100,
		VisitAvgDegree:  math.Round(visitAvgDegree*100) / 100,
		Density:         math.Round(density*10000) / 10000,
		SuspiciousEdges: suspiciousEdges,
	}
}

// FormatStats returns a human-readable string of the statistics
func (s *GraphStats) FormatStats() string {
	return fmt.Sprintf(`图统计信息:
  患者节点数: %d
  就诊节点数: %d
  总节点数: %d
  总边数: %d
  平均度数: %.2f
  患者平均度数: %.2f
  就诊平均度数: %.2f
  图密度: %.4f
  可疑边数: %d`,
		s.PatientCount,
		s.VisitCount,
		s.TotalNodes,
		s.TotalEdges,
		s.AvgDegree,
		s.PatientAvgDegree,
		s.VisitAvgDegree,
		s.Density,
		s.SuspiciousEdges,
	)
}
