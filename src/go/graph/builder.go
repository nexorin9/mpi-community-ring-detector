package graph

import (
	"fmt"
	"math/rand"
	"sort"

	"gonum.org/v1/gonum/graph"
	"gonum.org/v1/gonum/graph/simple"
)

// BipartiteGraph represents a patient-visit bipartite graph
type BipartiteGraph struct {
	Graph       *simple.Graph
	PatientNodes map[string]graph.Node
	VisitNodes   map[string]graph.Node
	EdgeList     []graph.Edge
}

// NewBipartiteGraph creates a new bipartite graph
func NewBipartiteGraph() *BipartiteGraph {
	return &BipartiteGraph{
		Graph:        simple.NewGraph(),
		PatientNodes: make(map[string]graph.Node),
		VisitNodes:   make(map[string]graph.Node),
		EdgeList:     make([]graph.Edge, 0),
	}
}

// AddPatientNode adds a patient node to the graph
func (bg *BipartiteGraph) AddPatientNode(patient *PatientNode) error {
	if _, exists := bg.PatientNodes[patient.ID]; exists {
		return fmt.Errorf("patient node %s already exists", patient.ID)
	}
	node := &PatientGraphNode{Patient: patient}
	bg.PatientNodes[patient.ID] = bg.Graph.NewNode(node)
	bg.Graph.AddNode(bg.PatientNodes[patient.ID])
	return nil
}

// AddVisitNode adds a visit node to the graph
func (bg *BipartiteGraph) AddVisitNode(visit *VisitNode) error {
	if _, exists := bg.VisitNodes[visit.ID]; exists {
		return fmt.Errorf("visit node %s already exists", visit.ID)
	}
	node := &VisitGraphNode{Visit: visit}
	bg.VisitNodes[visit.ID] = bg.Graph.NewNode(node)
	bg.Graph.AddNode(bg.VisitNodes[visit.ID])
	return nil
}

// AddEdge adds an edge between two nodes
func (bg *BipartiteGraph) AddEdge(sourceID, targetID string, edgeType EdgeType) error {
	sourceNode, ok := bg.PatientNodes[sourceID]
	if !ok {
		return fmt.Errorf("source node %s not found", sourceID)
	}
	targetNode, ok := bg.VisitNodes[targetID]
	if !ok {
		// Try finding as patient node for patient-to-patient edges
		targetNode, ok = bg.PatientNodes[targetID]
		if !ok {
			return fmt.Errorf("target node %s not found", targetID)
		}
	}

	edge := simple.NewEdge(sourceNode, targetNode)
	bg.Graph.SetEdge(edge)
	bg.EdgeList = append(bg.EdgeList, edge)
	return nil
}

// AddPatientVisitEdge adds a patient-visit edge
func (bg *BipartiteGraph) AddPatientVisitEdge(patientID, visitID string) error {
	return bg.AddEdge(patientID, visitID, EdgeTypePatientVisit)
}

// AddSuspiciousEdge adds a suspicious edge between patients
func (bg *BipartiteGraph) AddSuspiciousEdge(edge SuspiciousEdge) error {
	sourceNode, ok := bg.PatientNodes[edge.Source]
	if !ok {
		return fmt.Errorf("source patient %s not found", edge.Source)
	}
	targetNode, ok := bg.PatientNodes[edge.Target]
	if !ok {
		return fmt.Errorf("target patient %s not found", edge.Target)
	}

	graphEdge := simple.NewEdge(sourceNode, targetNode)
	bg.Graph.SetEdge(graphEdge)
	bg.EdgeList = append(bg.EdgeList, graphEdge)
	return nil
}

// GetPatientNode retrieves a patient node by ID
func (bg *BipartiteGraph) GetPatientNode(patientID string) (*PatientNode, bool) {
	node, ok := bg.PatientNodes[patientID]
	if !ok {
		return nil, false
	}
	if pgn, ok := node.(*PatientGraphNode); ok {
		return pgn.Patient, true
	}
	return nil, false
}

// GetVisitNode retrieves a visit node by ID
func (bg *BipartiteGraph) GetVisitNode(visitID string) (*VisitNode, bool) {
	node, ok := bg.VisitNodes[visitID]
	if !ok {
		return nil, false
	}
	if vgn, ok := node.(*VisitGraphNode); ok {
		return vgn.Visit, true
	}
	return nil, false
}

// GetAllNodes returns all nodes in the graph
func (bg *BipartiteGraph) GetAllNodes() []graph.Node {
	return graph.NodesOf(bg.Graph.Nodes())
}

// GetEdges returns all edges in the graph
func (bg *BipartiteGraph) GetEdges() []graph.Edge {
	return bg.EdgeList
}

// GetPatientCount returns the number of patient nodes
func (bg *BipartiteGraph) GetPatientCount() int {
	return len(bg.PatientNodes)
}

// GetVisitCount returns the number of visit nodes
func (bg *BipartiteGraph) GetVisitCount() int {
	return len(bg.VisitNodes)
}

// GetEdgeCount returns the number of edges
func (bg *BipartiteGraph) GetEdgeCount() int {
	return bg.Graph.EdgeCount()
}

// SamplePatients creates a sampled subgraph with at most maxPatients patient nodes.
// It prioritizes patients with the most suspicious edges (high-risk patients).
func (bg *BipartiteGraph) SamplePatients(maxPatients int) *BipartiteGraph {
	if bg.GetPatientCount() <= maxPatients {
		return bg // No sampling needed
	}

	// Calculate risk score for each patient based on their edge count
	type patientRisk struct {
		id         string
		riskScore  int
		visitCount int
	}

	risks := make([]patientRisk, 0, bg.GetPatientCount())
	for pid, node := range bg.PatientNodes {
		visitCount := 0
		riskScore := 0
		// Count visits and suspicious edges
		for _, edge := range bg.EdgeList {
			fromID := fmt.Sprintf("%v", edge.From().ID())
			toID := fmt.Sprintf("%v", edge.To().ID())
			if fromID == pid || toID == pid {
				visitCount++
				// Check if this is a suspicious edge
				if pgn, ok := node.(*PatientGraphNode); ok {
					if pgn.Patient.VisitCard != "" || pgn.Patient.IDCard != "" {
						riskScore += 2
					}
				}
			}
		}
		risks = append(risks, patientRisk{id: pid, riskScore: riskScore, visitCount: visitCount})
	}

	// Sort by risk score descending, then by visit count descending
	// This ensures high-risk patients are included first
	sort.Slice(risks, func(i, j int) bool {
		if risks[i].riskScore != risks[j].riskScore {
			return risks[i].riskScore > risks[j].riskScore
		}
		return risks[i].visitCount > risks[j].visitCount
	})

	// Select top maxPatients patients
	selected := make(map[string]bool)
	for i := 0; i < maxPatients && i < len(risks); i++ {
		selected[risks[i].id] = true
	}

	// Build sampled graph
	sampled := NewBipartiteGraph()

	// Add selected patient nodes
	for pid := range selected {
		if patient, ok := bg.GetPatientNode(pid); ok {
			sampled.AddPatientNode(patient)
		}
	}

	// Add visit nodes that are connected to selected patients
	for _, edge := range bg.EdgeList {
		fromID := fmt.Sprintf("%v", edge.From().ID())
		toID := fmt.Sprintf("%v", edge.To().ID())

		if selected[fromID] {
			// This is a patient-visit edge from a selected patient
			if visit, ok := bg.GetVisitNode(toID); ok {
				sampled.AddVisitNode(visit)
				sampled.AddPatientVisitEdge(fromID, toID)
			}
		} else if selected[toID] {
			// This is a patient-visit edge to a selected patient
			if visit, ok := bg.GetVisitNode(fromID); ok {
				sampled.AddVisitNode(visit)
				sampled.AddPatientVisitEdge(toID, fromID)
			}
		}
	}

	return sampled
}

// ShufflePatients creates a randomly sampled subgraph for stress testing.
// This is useful for testing performance on large datasets without processing all data.
func (bg *BipartiteGraph) ShufflePatients(maxPatients int, seed int64) *BipartiteGraph {
	if bg.GetPatientCount() <= maxPatients {
		return bg
	}

	r := rand.New(rand.NewSource(seed))

	// Get all patient IDs and shuffle them
	patientIDs := make([]string, 0, bg.GetPatientCount())
	for id := range bg.PatientNodes {
		patientIDs = append(patientIDs, id)
	}

	r.Shuffle(len(patientIDs), func(i, j int) {
		patientIDs[i], patientIDs[j] = patientIDs[j], patientIDs[i]
	})

	// Select first maxPatients
	selected := make(map[string]bool)
	for i := 0; i < maxPatients; i++ {
		selected[patientIDs[i]] = true
	}

	// Build sampled graph
	sampled := NewBipartiteGraph()

	// Add selected patient nodes
	for pid := range selected {
		if patient, ok := bg.GetPatientNode(pid); ok {
			sampled.AddPatientNode(patient)
		}
	}

	// Add visit nodes connected to selected patients
	for _, edge := range bg.EdgeList {
		fromID := fmt.Sprintf("%v", edge.From().ID())
		toID := fmt.Sprintf("%v", edge.To().ID())

		if selected[fromID] {
			if visit, ok := bg.GetVisitNode(toID); ok {
				sampled.AddVisitNode(visit)
				sampled.AddPatientVisitEdge(fromID, toID)
			}
		} else if selected[toID] {
			if visit, ok := bg.GetVisitNode(fromID); ok {
				sampled.AddVisitNode(visit)
				sampled.AddPatientVisitEdge(toID, fromID)
			}
		}
	}

	return sampled
}

// GetMemoryUsage returns estimated memory usage of the graph in bytes.
// This is useful for benchmarking and memory profiling.
func (bg *BipartiteGraph) GetMemoryUsage() int {
	// Estimate based on node and edge counts
	patientNodeSize := 200  // Estimated bytes per patient node
	visitNodeSize := 150   // Estimated bytes per visit node
	edgeSize := 64         // Estimated bytes per edge
	mapOverhead := 50      // Estimated bytes per map entry

	patientMem := bg.GetPatientCount() * (patientNodeSize + mapOverhead)
	visitMem := bg.GetVisitCount() * (visitNodeSize + mapOverhead)
	edgeMem := bg.GetEdgeCount() * (edgeSize + mapOverhead)

	return patientMem + visitMem + edgeMem
}
