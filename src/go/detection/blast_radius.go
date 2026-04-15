package detection

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"

	"mpi-ring-detector/community"
	"mpi-ring-detector/config"
	"mpi-ring-detector/graph"
)

// ImpactReport contains the impact scope for a suspicious community
type ImpactReport struct {
	CommunityID        int               `json:"community_id"`
	Score              float64           `json:"score"`
	PatientCount       int               `json:"patient_count"`
	AffectedVisits     int               `json:"affected_visits"`
	AffectedDepts      []string          `json:"affected_depts"`
	DeptCount          int               `json:"dept_count"`
	BillingTotal       float64           `json:"billing_total模拟值"`
	HighRiskEdges      int               `json:"high_risk_edges"`
	PatternTypes       []string          `json:"pattern_types"`
	PatientDetails     []PatientImpact   `json:"patient_details"`
}

// PatientImpact contains impact information for a single patient
type PatientImpact struct {
	PatientID     string    `json:"patient_id"`
	Name          string    `json:"name,omitempty"`
	VisitCount    int       `json:"visit_count"`
	DeptVisits    map[string]int `json:"dept_visits"`
	TotalBilling  float64   `json:"total_billing模拟值"`
	RiskFactors   []string  `json:"risk_factors"`
}

// CalculateImpact calculates the impact report for a suspicious community
func CalculateImpact(comm *community.Community, bg *graph.BipartiteGraph, score *CommunityScore) *ImpactReport {
	report := &ImpactReport{
		CommunityID:    comm.ID,
		Score:         score.Score,
		PatientCount:  len(comm.PatientIDs),
		AffectedVisits: len(comm.VisitIDs),
		AffectedDepts: make([]string, 0),
		DeptVisits:    make(map[string]int),
		PatternTypes:  score.PatternTypes,
		HighRiskEdges: score.HighRiskEdges,
		PatientDetails: make([]PatientImpact, 0),
	}

	// Collect affected departments
	deptSet := make(map[string]bool)
	patientDetails := make([]PatientImpact, 0)

	for _, pid := range comm.PatientIDs {
		patientImpact := PatientImpact{
			PatientID:   pid,
			DeptVisits:  make(map[string]int),
			RiskFactors: make([]string, 0),
		}

		// Get patient info
		if patient, ok := bg.GetPatientNode(pid); ok {
			patientImpact.Name = patient.Name
		}

		// Find all visits for this patient in the community
		patientVisitCount := 0
		for _, vid := range comm.VisitIDs {
			if visit, ok := bg.GetVisitNode(vid); ok {
				if visit.PatientID == pid {
					patientVisitCount++
					if visit.Dept != "" {
						deptSet[visit.Dept] = true
						patientImpact.DeptVisits[visit.Dept]++
					}
				}
			}
		}
		patientImpact.VisitCount = patientVisitCount

		// Calculate simulated billing using configurable amount
		cfg := config.Get()
		patientImpact.TotalBilling = float64(patientVisitCount) * cfg.BlastRadius.AvgBillingPerPatient
		report.BillingTotal += patientImpact.TotalBilling

		// Add risk factors based on suspicious edges
		for _, edge := range score.Edges {
			if edge.Source == pid || edge.Target == pid {
				patientImpact.RiskFactors = append(patientImpact.RiskFactors, edge.Description)
			}
		}

		patientDetails = append(patientDetails, patientImpact)
	}

	report.PatientDetails = patientDetails

	// Collect department list
	for dept := range deptSet {
		report.AffectedDepts = append(report.AffectedDepts, dept)
	}
	report.DeptCount = len(report.AffectedDepts)

	// Simulate billing total based on visits using configurable amount
	cfg := config.Get()
	report.BillingTotal = float64(report.AffectedVisits) * cfg.BlastRadius.AvgBillingPerVisit

	return report
}

// DeptVisits is a helper map for tracking department visits
type DeptVisits map[string]int

// GenerateImpactSummary generates impact reports for all suspicious communities
func GenerateImpactSummary(communities []community.Community, bg *graph.BipartiteGraph, scores []CommunityScore) []*ImpactReport {
	reports := make([]*ImpactReport, 0)

	// Create a map of community ID to score for quick lookup
	scoreMap := make(map[int]*CommunityScore)
	for i := range scores {
		scoreMap[scores[i].CommunityID] = &scores[i]
	}

	for i := range communities {
		comm := &communities[i]
		if len(comm.PatientIDs) < 2 {
			continue // Skip single-patient communities
		}

		score, ok := scoreMap[comm.ID]
		if !ok || score.Score == 0 {
			continue // Skip communities without anomaly scores
		}

		report := CalculateImpact(comm, bg, score)
		reports = append(reports, report)
	}

	return reports
}

// FormatImpactTable formats impact reports as a text table
func FormatImpactTable(reports []*ImpactReport) string {
	if len(reports) == 0 {
		return "无可疑社区影响报告"
	}

	var builder strings.Builder

	builder.WriteString("\n============================================================\n")
	builder.WriteString("                    可疑社区影响范围报告\n")
	builder.WriteString("============================================================\n\n")

	for i, report := range reports {
		builder.WriteString(fmt.Sprintf("【社区 #%d】异常评分: %.1f\n", report.CommunityID, report.Score))
		builder.WriteString(fmt.Sprintf("  患者数: %d | 就诊数: %d | 涉及科室数: %d\n",
			report.PatientCount, report.AffectedVisits, report.DeptCount))
		builder.WriteString(fmt.Sprintf("  高危边数: %d | 计费总额(模拟): ¥%.2f\n",
			report.HighRiskEdges, report.BillingTotal))

		if len(report.PatternTypes) > 0 {
			builder.WriteString(fmt.Sprintf("  异常模式: %s\n", strings.Join(report.PatternTypes, ", ")))
		}

		if len(report.AffectedDepts) > 0 {
			builder.WriteString(fmt.Sprintf("  涉及科室: %s\n", strings.Join(report.AffectedDepts, ", ")))
		}

		if len(report.PatientDetails) > 0 {
			builder.WriteString("  患者详情:\n")
			for j, p := range report.PatientDetails {
				if j >= 5 {
					builder.WriteString(fmt.Sprintf("    ... 及其他 %d 名患者\n", len(report.PatientDetails)-5))
					break
				}
				builder.WriteString(fmt.Sprintf("    - %s (ID: %s): %d次就诊, ¥%.2f\n",
					p.Name, p.PatientID, p.VisitCount, p.TotalBilling))
				if len(p.RiskFactors) > 0 {
					for _, rf := range p.RiskFactors {
						builder.WriteString(fmt.Sprintf("      ⚠ %s\n", rf))
					}
				}
			}
		}

		if i < len(reports)-1 {
			builder.WriteString("\n------------------------------------------------------------\n")
		}
	}

	builder.WriteString("\n============================================================\n")
	builder.WriteString(fmt.Sprintf("共检测到 %d 个可疑社区\n", len(reports)))
	builder.WriteString("============================================================\n")

	return builder.String()
}

// ExportImpactReportsToJSON exports impact reports to JSON format
func ExportImpactReportsToJSON(reports []*ImpactReport) ([]byte, error) {
	return json.MarshalIndent(reports, "", "  ")
}

// ExportImpactReportsToCSV exports impact reports to CSV format
func ExportImpactReportsToCSV(reports []*ImpactReport) ([]byte, error) {
	var builder strings.Builder
	writer := csv.NewWriter(&builder)

	// Write header
	header := []string{
		"社区ID", "异常评分", "患者数", "就诊数", "科室数",
		"计费总额(模拟)", "高危边数", "异常模式", "涉及科室",
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}

	// Write data rows
	for _, report := range reports {
		row := []string{
			fmt.Sprintf("%d", report.CommunityID),
			fmt.Sprintf("%.1f", report.Score),
			fmt.Sprintf("%d", report.PatientCount),
			fmt.Sprintf("%d", report.AffectedVisits),
			fmt.Sprintf("%d", report.DeptCount),
			fmt.Sprintf("%.2f", report.BillingTotal),
			fmt.Sprintf("%d", report.HighRiskEdges),
			strings.Join(report.PatternTypes, "|"),
			strings.Join(report.AffectedDepts, "|"),
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	return []byte(builder.String()), nil
}

// ExportPatientImpactsToCSV exports patient-level impact data to CSV
func ExportPatientImpactsToCSV(reports []*ImpactReport) ([]byte, error) {
	var builder strings.Builder
	writer := csv.NewWriter(&builder)

	// Write header
	header := []string{
		"社区ID", "患者ID", "患者姓名", "就诊次数", "计费总额(模拟)",
		"风险因素",
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}

	// Write data rows
	for _, report := range reports {
		for _, p := range report.PatientDetails {
			row := []string{
				fmt.Sprintf("%d", report.CommunityID),
				p.PatientID,
				p.Name,
				fmt.Sprintf("%d", p.VisitCount),
				fmt.Sprintf("%.2f", p.TotalBilling),
				strings.Join(p.RiskFactors, "|"),
			}
			if err := writer.Write(row); err != nil {
				return nil, err
			}
		}
	}

	writer.Flush()
	return []byte(builder.String()), nil
}
