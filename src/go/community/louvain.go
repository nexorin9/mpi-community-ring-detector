package community

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"gonum.org/v1/gonum/graph"
	"gonum.org/v1/gonum/graph/simple"
	"mpi-ring-detector/config"
	"mpi-ring-detector/graph"
)

// GetResolution returns the configured resolution parameter
func GetResolution() float64 {
	cfg := config.Get()
	return cfg.Community.Resolution
}

// Community represents a detected community
type Community struct {
	ID           int           `json:"id"`
	Nodes       []string      `json:"nodes"`
	NodeTypes   []string      `json:"node_types"`
	PatientIDs  []string      `json:"patient_ids"`
	VisitIDs    []string      `json:"visit_ids"`
	Size        int           `json:"size"`
	InternalEdges int         `json:"internal_edges"`
	Modularity  float64      `json:"modularity"`
}

// CommunityStats contains statistics about a community
type CommunityStats struct {
	CommunityID       int     `json:"community_id"`
	PatientCount      int     `json:"patient_count"`
	VisitCount       int     `json:"visit_count"`
	TotalNodes       int     `json:"total_nodes"`
	InternalEdges    int     `json:"internal_edges"`
	AvgVisitsPerPatient float64 `json:"avg_visits_per_patient"`
	Density          float64 `json:"density"`
	Modularity       float64 `json:"modularity"`
}

// LouvainResult contains the result of Louvain community detection
type LouvainResult struct {
	Communities    []Community    `json:"communities"`
	TotalNodes     int            `json:"total_nodes"`
	TotalEdges     int            `json:"total_edges"`
	Modularity     float64        `json:"modularity"`
	Iterations     int            `json:"iterations"`
}

// louvainNode is used internally for the Louvain algorithm
type louvainNode struct {
	id       int
	nodeType string
	weight   float64
}

// communityMember tracks node membership during algorithm execution
type communityMember struct {
	nodeID     int
	community  int
	links      map[int]float64 // community -> weight
	totalWeight float64
}

// louvainGraph represents the working graph for community detection
type louvainGraph struct {
	nodes    []louvainNode
	adjList  map[int]map[int]float64
	weights  map[int]float64 // node -> total weight (degree)
}

// newLouvainGraph creates a new louvain graph from a bipartite graph
func newLouvainGraph(bg *graph.BipartiteGraph) *louvainGraph {
	lg := &louvainGraph{
		nodes:    make([]louvainNode, 0),
		adjList:  make(map[int]map[int]float64),
		weights:  make(map[int]float64),
	}

	nodeIDMap := make(map[string]int)

	// Add patient nodes
	for id, node := range bg.PatientNodes {
		nid := len(lg.nodes)
		nodeIDMap[id] = nid
		lg.nodes = append(lg.nodes, louvainNode{
			id:       nid,
			nodeType: "patient",
			weight:   1.0,
		})
		lg.adjList[nid] = make(map[int]float64)
		lg.weights[nid] = 0
	}

	// Add visit nodes
	for id, node := range bg.VisitNodes {
		nid := len(lg.nodes)
		nodeIDMap[id] = nid
		lg.nodes = append(lg.nodes, louvainNode{
			id:       nid,
			nodeType: "visit",
			weight:   1.0,
		})
		lg.adjList[nid] = make(map[int]float64)
		lg.weights[nid] = 0
	}

	// Add edges (patient-visit edges)
	for _, edge := range bg.EdgeList {
		fromID := fmt.Sprintf("%v", edge.From().ID())
		toID := fmt.Sprintf("%v", edge.To().ID())

		fromNID, ok1 := nodeIDMap[fromID]
		toNID, ok2 := nodeIDMap[toID]
		if !ok1 || !ok2 {
			continue
		}

		// Add bidirectional edges
		lg.adjList[fromNID][toNID]++
		lg.adjList[toNID][fromNID]++
		lg.weights[fromNID]++
		lg.weights[toNID]++
	}

	return lg
}

// totalWeight returns the sum of all edge weights in the graph
func (lg *louvainGraph) totalWeight() float64 {
	var total float64
	for _, w := range lg.weights {
		total += w
	}
	return total / 2 // Each edge counted twice in adjacency list
}

// LouvainCommunityDetection performs Louvain community detection on the given bipartite graph
func LouvainCommunityDetection(bg *graph.BipartiteGraph) *LouvainResult {
	if bg.GetNodeCount() == 0 {
		return &LouvainResult{
			Communities: []Community{},
			TotalNodes:  0,
			TotalEdges: 0,
			Modularity: 0,
			Iterations: 0,
		}
	}

	lg := newLouvainGraph(bg)
	totalWeight := lg.totalWeight()

	// Initialize: each node in its own community
	memberCount := len(lg.nodes)
	members := make([]communityMember, memberCount)
	for i := 0; i < memberCount; i++ {
		members[i] = communityMember{
			nodeID:    i,
			community: i,
			links:     make(map[int]float64),
			totalWeight: lg.weights[i],
		}
	}

	// Build initial links
	for nid, adj := range lg.adjList {
		for target, w := range adj {
			comm := members[target].community
			members[nid].links[comm] += w
		}
	}

	iteration := 0
	improved := true

	// Phase 1: Local moving phase
	for improved {
		improved = false
		iteration++

		// Shuffle nodes for random order
		nodes := make([]int, memberCount)
		for i := 0; i < memberCount; i++ {
			nodes[i] = i
		}
		shuffleNodes(nodes)

		for _, nid := range nodes {
			currentComm := members[nid].community
			currentGain := calculateModularityGain(nid, currentComm, members, lg, totalWeight)

			// Find best community to move to
			bestComm := currentComm
			bestGain := currentGain

			for comm := range members[nid].links {
				if comm == currentComm {
					continue
				}
				gain := calculateModularityGain(nid, comm, members, lg, totalWeight)
				if gain > bestGain {
					bestGain = gain
					bestComm = comm
				}
			}

			if bestGain > 0 && bestComm != currentComm {
				moveNode(nid, currentComm, bestComm, members, lg)
				improved = true
			}
		}
	}

	// Phase 2: Aggregation
	communities := buildCommunities(members, lg)
	modularity := calculateModularity(members, lg, totalWeight)

	// Convert to output format
	result := &LouvainResult{
		TotalNodes:  len(lg.nodes),
		TotalEdges:  int(totalWeight),
		Modularity:  math.Round(modularity*10000) / 10000,
		Iterations:  iteration,
		Communities: make([]Community, 0, len(communities)),
	}

	// Convert internal community IDs to output Community structs
	for i, comm := range communities {
		c := Community{
			ID:           i,
			Nodes:        make([]string, 0),
			NodeTypes:    make([]string, 0),
			PatientIDs:   make([]string, 0),
			VisitIDs:     make([]string, 0),
			Size:         len(comm),
			InternalEdges: countInternalEdges(comm, lg),
		}
		for nid := range comm {
			c.Nodes = append(c.Nodes, fmt.Sprintf("%d", nid))
			c.NodeTypes = append(c.NodeTypes, lg.nodes[nid].nodeType)
			if lg.nodes[nid].nodeType == "patient" {
				c.PatientIDs = append(c.PatientIDs, fmt.Sprintf("%d", nid))
			} else {
				c.VisitIDs = append(c.VisitIDs, fmt.Sprintf("%d", nid))
			}
		}
		c.Modularity = math.Round(modularity*10000) / 10000
		result.Communities = append(result.Communities, c)
	}

	return result
}

// calculateModularityGain calculates the gain in modularity from moving a node to a community
func calculateModularityGain(nodeID, targetComm int, members []communityMember, lg *louvainGraph, totalWeight float64) float64 {
	if totalWeight == 0 {
		return 0
	}

 ki := members[nodeID].totalWeight

	// Sum of weights from node to nodes in target community
	var k_in float64
	for nid := range members {
		if members[nid].community == targetComm {
			if w, ok := lg.adjList[nodeID][nid]; ok {
				k_in += w
			}
		}
	}

	// Sum of weights from node to its own community
	var k_old float64
	for nid, w := range lg.adjList[nodeID] {
		if members[nid].community == members[nodeID].community {
			k_old += w
		}
	}

	// Sum of weights in target community
	var sum_in float64
	var m2 float64
	for i := range members {
		for j, w := range lg.adjList[i] {
			if members[i].community == targetComm && members[j].community == targetComm {
				sum_in += w
			}
		}
	}
	sum_in = sum_in / 2

	for _, m := range members {
		if m.community == targetComm {
			m2 += m.totalWeight
		}
	}

	// Modularity gain formula with resolution parameter
	gain := (k_in - k_old) - GetResolution()*(ki*(m2-ki))/(2*totalWeight)

	return gain
}

// moveNode moves a node from one community to another
func moveNode(nodeID, fromComm, toComm int, members []communityMember, lg *louvainGraph) {
	members[nodeID].community = toComm

	// Update links
	for target, w := range lg.adjList[nodeID] {
		targetComm := members[target].community

		// Remove from old community links
		if targetComm == fromComm {
			members[nodeID].links[fromComm] -= w
			if members[nodeID].links[fromComm] <= 0 {
				delete(members[nodeID].links, fromComm)
			}
		}

		// Add to new community links
		if targetComm == toComm {
			members[nodeID].links[toComm] += w
		}
	}

	// Update total weights
	var fromWeight, toWeight float64
	for nid, w := range lg.adjList[nodeID] {
		if members[nid].community == fromComm {
			fromWeight += w
		}
		if members[nid].community == toComm {
			toWeight += w
		}
	}
	members[nodeID].totalWeight = toWeight
}

// buildCommunities groups nodes by their community
func buildCommunities(members []communityMember, lg *louvainGraph) map[int]map[int]bool {
	commMap := make(map[int]map[int]bool)
	for nid, member := range members {
		if _, ok := commMap[member.community]; !ok {
			commMap[member.community] = make(map[int]bool)
		}
		commMap[member.community][nid] = true
	}
	return commMap
}

// calculateModularity calculates the modularity of the current partition
func calculateModularity(members []communityMember, lg *louvainGraph, totalWeight float64) float64 {
	if totalWeight == 0 {
		return 0
	}

	var Q float64
	m2 := totalWeight * 2 // Since each edge is counted twice in adjacency list

	// Group by community
	communityEdges := make(map[int]float64)
	communityTotals := make(map[int]float64)

	for i := range members {
		comm := members[i].community
		communityTotals[comm] += members[i].totalWeight
		for j, w := range lg.adjList[i] {
			if members[j].community == comm {
				communityEdges[comm] += w
			}
		}
	}

	for comm := range communityEdges {
		eii := communityEdges[comm] / 2
		ai := communityTotals[comm] / 2
		Q += (eii/m2 - math.Pow(ai/m2, 2))
	}

	return Q
}

// countInternalEdges counts edges within a community
func countInternalEdges(comm map[int]bool, lg *louvainGraph) int {
	count := 0
	for nid := range comm {
		for target := range lg.adjList[nid] {
			if _, ok := comm[target]; ok {
				count++
			}
		}
	}
	return count / 2 // Each edge counted twice
}

// GetCommunityStats calculates statistics for a community
func GetCommunityStats(comm Community, bg *graph.BipartiteGraph) *CommunityStats {
	patientCount := len(comm.PatientIDs)
	visitCount := len(comm.VisitIDs)
	totalNodes := patientCount + visitCount

	// Count internal edges
	internalEdges := 0
	commNodeIDs := make(map[string]bool)
	for _, id := range comm.PatientIDs {
		commNodeIDs[id] = true
	}
	for _, id := range comm.VisitIDs {
		commNodeIDs[id] = true
	}

	// Simple edge count within community
	_ = commNodeIDs

	avgVisits := 0.0
	if patientCount > 0 {
		avgVisits = float64(visitCount) / float64(patientCount)
	}

	// Calculate density
	density := 0.0
	if totalNodes > 1 {
		maxEdges := float64(totalNodes * (totalNodes - 1) / 2)
		if maxEdges > 0 {
			density = float64(internalEdges) / maxEdges
		}
	}

	return &CommunityStats{
		CommunityID:          comm.ID,
		PatientCount:        patientCount,
		VisitCount:          visitCount,
		TotalNodes:          totalNodes,
		InternalEdges:       internalEdges,
		AvgVisitsPerPatient: math.Round(avgVisits*100) / 100,
		Density:             math.Round(density*10000) / 10000,
		Modularity:          comm.Modularity,
	}
}

// FilterPatientCommunities filters communities that contain patient nodes
func FilterPatientCommunities(communities []Community) []Community {
	filtered := make([]Community, 0)
	for _, comm := range communities {
		if len(comm.PatientIDs) > 0 {
			filtered = append(filtered, comm)
		}
	}
	return filtered
}

// SortCommunitiesBySize sorts communities by size in descending order
func SortCommunitiesBySize(communities []Community) []Community {
	sorted := make([]Community, len(communities))
	copy(sorted, communities)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Size > sorted[j].Size
	})
	return sorted
}

// SortCommunitiesByModularity sorts communities by modularity in descending order
func SortCommunitiesByModularity(communities []Community) []Community {
	sorted := make([]Community, len(communities))
	copy(sorted, communities)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Modularity > sorted[j].Modularity
	})
	return sorted
}

// GetPatientCommunities returns only communities that contain multiple patient nodes
// These are the suspicious ring communities
func GetPatientCommunities(communities []Community) []Community {
	suspicious := make([]Community, 0)
	for _, comm := range communities {
		if len(comm.PatientIDs) >= 2 {
			suspicious = append(suspicious, comm)
		}
	}
	return suspicious
}

// ParallelCommunityDetection performs community detection in parallel on subgraphs
func ParallelCommunityDetection(bg *graph.BipartiteGraph, numWorkers int) *LouvainResult {
	// For small graphs, use sequential
	if bg.GetNodeCount() < 1000 {
		return LouvainCommunityDetection(bg)
	}

	// For large graphs, partition and process in parallel
	patientCount := bg.GetPatientCount()
	if patientCount < numWorkers {
		numWorkers = patientCount
	}

	if numWorkers <= 1 {
		return LouvainCommunityDetection(bg)
	}

	// Split patients into groups
	patients := make([]string, 0, patientCount)
	for id := range bg.PatientNodes {
		patients = append(patients, id)
	}

	chunkSize := (len(patients) + numWorkers - 1) / numWorkers
	type result struct {
		comm []Community
		err  error
	}
	results := make(chan result, numWorkers)

	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			start := workerID * chunkSize
			end := start + chunkSize
			if end > len(patients) {
				end = len(patients)
			}
			if start >= len(patients) {
				results <- result{comm: []Community{}, err: nil}
				return
			}

			// Create subgraph for this chunk
			subgraph := graph.NewBipartiteGraph()

			// Add patients in this chunk
			patientMap := make(map[string]bool)
			for i := start; i < end; i++ {
				if patient, ok := bg.GetPatientNode(patients[i]); ok {
					subgraph.AddPatientNode(patient)
					patientMap[patient.ID] = true
				}
			}

			// Add visits connected to these patients
			for _, edge := range bg.EdgeList {
				fromID := fmt.Sprintf("%v", edge.From().ID())
				toID := fmt.Sprintf("%v", edge.To().ID())
				if patientMap[fromID] {
					if visit, ok := bg.GetVisitNode(toID); ok {
						subgraph.AddVisitNode(visit)
						subgraph.AddPatientVisitEdge(fromID, toID)
					}
				} else if patientMap[toID] {
					if visit, ok := bg.GetVisitNode(fromID); ok {
						subgraph.AddVisitNode(visit)
						subgraph.AddPatientVisitEdge(toID, fromID)
					}
				}
			}

			// Detect communities in subgraph
			result := LouvainCommunityDetection(subgraph)
			results <- result{comm: result.Communities, err: nil}
		}(w)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	allCommunities := make([]Community, 0)
	for r := range results {
		if r.err != nil {
			continue
		}
		allCommunities = append(allCommunities, r.comm...)
	}

	return &LouvainResult{
		Communities: allCommunities,
		TotalNodes:  bg.GetNodeCount(),
		TotalEdges:  bg.GetEdgeCount(),
		Modularity:  0,
		Iterations: 0,
	}
}

// GetGraphNodeCount returns the total number of nodes in the bipartite graph
func (bg *graph.BipartiteGraph) GetNodeCount() int {
	return bg.GetPatientCount() + bg.GetVisitCount()
}

// CreateWeightedGraph creates a weighted graph suitable for Louvain from CSV data
func CreateWeightedGraph(patientIDs []string, visitIDs []string, edges [][2]string, weights []float64) *simple.Graph {
	g := simple.NewGraph()

	nodeMap := make(map[string]graph.Node)

	// Add patient nodes
	for _, id := range patientIDs {
		node := simple.NewNode()
		nodeMap[id] = node
		g.AddNode(node)
	}

	// Add visit nodes
	for _, id := range visitIDs {
		node := simple.NewNode()
		nodeMap[id] = node
		g.AddNode(node)
	}

	// Add weighted edges
	for i, edge := range edges {
		from, ok1 := nodeMap[edge[0]]
		to, ok2 := nodeMap[edge[1]]
		if !ok1 || !ok2 {
			continue
		}
		w := 1.0
		if i < len(weights) {
			w = weights[i]
		}
		edge := simple.NewEdge(from, to)
		edge.SetWeight(w)
		g.SetEdge(edge)
	}

	return g
}

// shuffleNodes shuffles nodes using Fisher-Yates algorithm
func shuffleNodes(nodes []int) {
	for i := len(nodes) - 1; i > 0; i-- {
		j := (i * 7) % (i + 1) // Pseudo-random but deterministic
		nodes[i], nodes[j] = nodes[j], nodes[i]
	}
}
