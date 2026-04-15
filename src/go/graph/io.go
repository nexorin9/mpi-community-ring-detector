package graph

import (
	"encoding/json"
	"fmt"
	"os"
)

// GraphJSON represents the JSON structure for graph serialization
type GraphJSON struct {
	Nodes    []json.RawMessage `json:"nodes"`
	Edges    []EdgeJSON        `json:"edges"`
	Metadata MetadataJSON      `json:"metadata"`
}

// EdgeJSON represents an edge in JSON format
type EdgeJSON struct {
	Source string   `json:"source"`
	Target string   `json:"target"`
	Type   EdgeType `json:"type"`
}

// MetadataJSON represents metadata in JSON format
type MetadataJSON struct {
	PatientCount int `json:"patient_count"`
	VisitCount   int `json:"visit_count"`
	EdgeCount    int `json:"edge_count"`
}

// LoadGraphFromJSON loads a graph from a JSON file
func LoadGraphFromJSON(filepath string) (*BipartiteGraph, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return ParseGraphJSON(data)
}

// ParseGraphJSON parses JSON data into a BipartiteGraph
func ParseGraphJSON(data []byte) (*BipartiteGraph, error) {
	bg := NewBipartiteGraph()

	// Parse the JSON structure
	var raw struct {
		Nodes    []map[string]interface{} `json:"nodes"`
		Edges    []map[string]interface{} `json:"edges"`
		Metadata MetadataJSON             `json:"metadata"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Add patient nodes
	for _, node := range raw.Nodes {
		nodeType, ok := node["type"].(string)
		if !ok {
			continue
		}

		if nodeType == "patient" {
			patient := &PatientNode{
				ID:        getString(node, "id"),
				Name:      getString(node, "name"),
				IDCard:    getString(node, "id_card"),
				VisitCard: getString(node, "visit_card"),
				Address:   getString(node, "address"),
				Phone:     getString(node, "phone"),
				BirthDate: getString(node, "birth_date"),
				Gender:    getString(node, "gender"),
			}
			if err := bg.AddPatientNode(patient); err != nil {
				return nil, fmt.Errorf("failed to add patient node: %w", err)
			}
		} else if nodeType == "visit" {
			visit := &VisitNode{
				ID:        getString(node, "id"),
				PatientID: getString(node, "patient_id"),
				VisitDate: getString(node, "visit_date"),
				Dept:      getString(node, "dept"),
				VisitType: getString(node, "visit_type"),
			}
			if err := bg.AddVisitNode(visit); err != nil {
				return nil, fmt.Errorf("failed to add visit node: %w", err)
			}
		}
	}

	// Add edges
	for _, edge := range raw.Edges {
		source := getString(edge, "source")
		target := getString(edge, "target")
		edgeType := EdgeType(getString(edge, "type"))

		if edgeType == EdgeTypePatientVisit {
			if err := bg.AddPatientVisitEdge(source, target); err != nil {
				return nil, fmt.Errorf("failed to add patient-visit edge: %w", err)
			}
		} else {
			suspiciousEdge := SuspiciousEdge{
				Source: source,
				Target: target,
				Type:   edgeType,
			}
			if err := bg.AddSuspiciousEdge(suspiciousEdge); err != nil {
				return nil, fmt.Errorf("failed to add suspicious edge: %w", err)
			}
		}
	}

	return bg, nil
}

// ExportToJSON exports the graph to JSON format compatible with Python adapter
func (bg *BipartiteGraph) ExportToJSON() ([]byte, error) {
	nodes := make([]interface{}, 0)
	edges := make([]EdgeJSON, 0)

	// Add patient nodes
	for _, node := range bg.PatientNodes {
		if pgn, ok := node.(*PatientGraphNode); ok {
			nodes = append(nodes, pgn.Patient)
		}
	}

	// Add visit nodes
	for _, node := range bg.VisitNodes {
		if vgn, ok := node.(*VisitGraphNode); ok {
			nodes = append(nodes, vgn.Visit)
		}
	}

	// Add edges (only patient_visit type for export)
	for _, edge := range bg.EdgeList {
		fromID := fmt.Sprintf("%v", edge.From().ID())
		toID := fmt.Sprintf("%v", edge.To().ID())

		// Determine edge type based on connected nodes
		var edgeType EdgeType
		if _, fromIsPatient := bg.PatientNodes[fromID]; fromIsPatient {
			if _, toIsVisit := bg.VisitNodes[toID]; toIsVisit {
				edgeType = EdgeTypePatientVisit
			}
		}

		edges = append(edges, EdgeJSON{
			Source: fromID,
			Target: toID,
			Type:   edgeType,
		})
	}

	metadata := MetadataJSON{
		PatientCount: bg.GetPatientCount(),
		VisitCount:   bg.GetVisitCount(),
		EdgeCount:    len(edges),
	}

	output := struct {
		Nodes    interface{}  `json:"nodes"`
		Edges    []EdgeJSON  `json:"edges"`
		Metadata MetadataJSON `json:"metadata"`
	}{
		Nodes:    nodes,
		Edges:    edges,
		Metadata: metadata,
	}

	return json.MarshalIndent(output, "", "  ")
}

// SaveGraph saves the graph to a JSON file
func (bg *BipartiteGraph) SaveGraph(filepath string) error {
	data, err := bg.ExportToJSON()
	if err != nil {
		return fmt.Errorf("failed to export graph: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// getString safely extracts a string from a map
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
