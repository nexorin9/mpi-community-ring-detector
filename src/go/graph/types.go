package graph

// NodeType represents the type of node in the bipartite graph
type NodeType string

const (
	NodeTypePatient NodeType = "patient"
	NodeTypeVisit  NodeType = "visit"
)

// EdgeType represents the type of edge in the graph
type EdgeType string

const (
	EdgeTypePatientVisit        EdgeType = "patient_visit"
	EdgeTypeSharedVisitCard    EdgeType = "shared_visit_card"
	EdgeTypeSameIDCard         EdgeType = "same_id_card"
	EdgeTypeHighAddressOverlap EdgeType = "high_address_overlap"
)

// PatientNode represents a patient node in the graph
type PatientNode struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IDCard    string `json:"id_card"`
	VisitCard string `json:"visit_card"`
	Address   string `json:"address"`
	Phone     string `json:"phone,omitempty"`
	BirthDate string `json:"birth_date,omitempty"`
	Gender    string `json:"gender,omitempty"`
}

// VisitNode represents a visit node in the graph
type VisitNode struct {
	ID         string `json:"id"`
	PatientID  string `json:"patient_id"`
	VisitDate  string `json:"visit_date"`
	Dept       string `json:"dept"`
	VisitType  string `json:"visit_type,omitempty"`
}

// SuspiciousEdge represents a suspicious connection between patients
type SuspiciousEdge struct {
	Source      string   `json:"source"`
	Target      string   `json:"target"`
	Type        EdgeType `json:"type"`
	Pattern     string   `json:"pattern,omitempty"`
	VisitCard   string   `json:"visit_card,omitempty"`
	IDCard      string   `json:"id_card,omitempty"`
	Address     string   `json:"address,omitempty"`
	Description string   `json:"description,omitempty"`
}

// GraphNode is a generic node interface for the graph library
type GraphNode interface {
	GetID() string
	GetType() NodeType
}

// PatientGraphNode wraps PatientNode for gonum/graph compatibility
type PatientGraphNode struct {
	Patient *PatientNode
}

// GetID returns the patient ID
func (n *PatientGraphNode) GetID() string {
	return n.Patient.ID
}

// GetType returns the node type
func (n *PatientGraphNode) GetType() NodeType {
	return NodeTypePatient
}

// VisitGraphNode wraps VisitNode for gonum/graph compatibility
type VisitGraphNode struct {
	Visit *VisitNode
}

// GetID returns the visit ID
func (n *VisitGraphNode) GetID() string {
	return n.Visit.ID
}

// GetType returns the node type
func (n *VisitGraphNode) GetType() NodeType {
	return NodeTypeVisit
}

// GraphMetadata contains metadata about the graph
type GraphMetadata struct {
	PatientCount int `json:"patient_count"`
	VisitCount   int `json:"visit_count"`
	EdgeCount    int `json:"edge_count"`
}

// GraphData represents the complete graph structure
type GraphData struct {
	Nodes     []interface{}   `json:"nodes"`
	Edges     []SuspiciousEdge `json:"edges"`
	Metadata  GraphMetadata   `json:"metadata"`
}
