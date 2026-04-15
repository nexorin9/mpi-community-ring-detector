package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"mpi-ring-detector/community"
	"mpi-ring-detector/config"
	"mpi-ring-detector/detection"
	"mpi-ring-detector/graph"
)

// APIError represents a user-friendly JSON error response
type APIError struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Detail  string `json:"detail,omitempty"`
	Time    string `json:"time"`
}

// writeJSONError writes a user-friendly JSON error response
func writeJSONError(w http.ResponseWriter, code int, message string, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIError{
		Error:  message,
		Code:   code,
		Detail: detail,
		Time:   time.Now().Format(time.RFC3339),
	})
}

// initLogger initializes the slog logger with config-based log level
func initLogger() {
	cfg := config.Get()
	level := cfg.Logging.Level

	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn", "warning":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slogLevel,
	})))
}

// corsMiddleware adds CORS headers to responses for cross-origin requests from web frontends
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Max-Age", "86400")

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Server represents the HTTP API server
type Server struct {
	httpServer *http.Server
	graph      *graph.BipartiteGraph
	communities []community.Community
	scores     []detection.CommunityScore
	mu         sync.RWMutex
}

// NewServer creates a new API server
func NewServer(addr string) *Server {
	// Initialize logger with config-based log level
	initLogger()

	// Load config to get default address if not specified
	if addr == "" {
		addr = config.Get().API.Address
	}

	slog.Info("Initializing API server", "address", addr)

	mux := http.NewServeMux()
	s := &Server{
		httpServer: &http.Server{
			Addr:    addr,
			Handler: corsMiddleware(mux), // Wrap with CORS middleware
		},
		graph:      nil,
		communities: nil,
		scores:     nil,
	}

	mux.HandleFunc("/api/graph/upload", s.handleGraphUpload)
	mux.HandleFunc("/api/detect", s.handleDetect)
	mux.HandleFunc("/api/communities", s.handleCommunities)
	mux.HandleFunc("/api/community/", s.handleCommunityDetail)
	mux.HandleFunc("/api/stats", s.handleStats)
	mux.HandleFunc("/api/impact", s.handleImpact)
	mux.HandleFunc("/health", s.handleHealth)

	return s
}

// Start starts the API server
func (s *Server) Start() error {
	slog.Info("Starting API server", "addr", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	slog.Info("Shutting down API server")
	return s.httpServer.Close()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleGraphUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed", "Only POST is supported for this endpoint")
		return
	}

	var req struct {
		GraphJSON []byte `json:"graph_json"`
		FilePath  string `json:"file_path"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Try to read from body directly
		data, err := os.ReadFile(req.FilePath)
		if err != nil {
			slog.Error("Failed to read graph file", "error", err)
			writeJSONError(w, http.StatusBadRequest, "Failed to read graph", err.Error())
			return
		}
		req.GraphJSON = data
	}

	bg, err := graph.ParseGraphJSON(req.GraphJSON)
	if err != nil {
		slog.Error("Failed to parse graph", "error", err)
		writeJSONError(w, http.StatusBadRequest, "Failed to parse graph", err.Error())
		return
	}

	s.mu.Lock()
	s.graph = bg
	s.communities = nil // Reset communities after new graph upload
	s.scores = nil
	s.mu.Unlock()

	slog.Info("Graph uploaded successfully", "patients", bg.GetPatientCount(), "visits", bg.GetVisitCount(), "edges", bg.GetEdgeCount())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":         "ok",
		"patient_count":  bg.GetPatientCount(),
		"visit_count":    bg.GetVisitCount(),
		"edge_count":     bg.GetEdgeCount(),
	})
}

func (s *Server) handleDetect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed", "Only POST is supported for this endpoint")
		return
	}

	s.mu.RLock()
	bg := s.graph
	s.mu.RUnlock()

	if bg == nil {
		slog.Warn("Detection attempted without graph loaded")
		writeJSONError(w, http.StatusBadRequest, "Graph not loaded", "Please upload a graph first using POST /api/graph/upload")
		return
	}

	var req struct {
		Threshold float64 `json:"threshold"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Use threshold from config as default
		req.Threshold = config.Get().Detection.Threshold
	}

	slog.Info("Starting community detection", "threshold", req.Threshold)

	// Run community detection
	louvainResult := community.LouvainCommunityDetection(bg)

	// Filter patient communities
	patientCommunities := community.GetPatientCommunities(louvainResult.Communities)

	// Score communities
	result := detection.RankCommunities(patientCommunities, bg, req.Threshold)

	s.mu.Lock()
	s.communities = patientCommunities
	s.scores = result.Communities
	s.mu.Unlock()

	slog.Info("Detection completed", "total_communities", result.TotalScanned, "high_risk", result.HighRiskCount)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleCommunities(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	communities := s.communities
	scores := s.scores
	s.mu.RUnlock()

	if communities == nil {
		slog.Warn("Communities requested but no detection results available")
		writeJSONError(w, http.StatusBadRequest, "No detection results", "Please run detection first using POST /api/detect")
		return
	}

	// Create a map of community ID to score for response
	scoreMap := make(map[int]detection.CommunityScore)
	for i := range scores {
		scoreMap[scores[i].CommunityID] = scores[i]
	}

	result := make([]map[string]interface{}, 0, len(communities))
	for i := range communities {
		comm := &communities[i]
		if score, ok := scoreMap[comm.ID]; ok {
			result = append(result, map[string]interface{}{
				"community_id":   comm.ID,
				"patient_count":  len(comm.PatientIDs),
				"visit_count":    len(comm.VisitIDs),
				"score":          score.Score,
				"high_risk_edges": score.HighRiskEdges,
				"pattern_types":  score.PatternTypes,
			})
		}
	}

	slog.Debug("Communities retrieved", "count", len(result))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"communities": result,
		"total":       len(result),
	})
}

func (s *Server) handleCommunityDetail(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	communities := s.communities
	scores := s.scores
	bg := s.graph
	s.mu.RUnlock()

	if communities == nil {
		slog.Warn("Community detail requested but no detection results available")
		writeJSONError(w, http.StatusBadRequest, "No detection results", "Please run detection first using POST /api/detect")
		return
	}

	// Extract community ID from path
	var communityID int
	if _, err := fmt.Sscanf(r.URL.Path, "/api/community/%d", &communityID); err != nil {
		slog.Warn("Invalid community ID format", "path", r.URL.Path)
		writeJSONError(w, http.StatusBadRequest, "Invalid community ID", "Community ID must be an integer")
		return
	}

	// Find the community
	var found *community.Community
	var score *detection.CommunityScore
	for i := range communities {
		if communities[i].ID == communityID {
			found = &communities[i]
			break
		}
	}

	if found == nil {
		slog.Warn("Community not found", "community_id", communityID)
		writeJSONError(w, http.StatusNotFound, "Community not found", fmt.Sprintf("No community with ID %d", communityID))
		return
	}

	// Find the score
	for i := range scores {
		if scores[i].CommunityID == communityID {
			score = &scores[i]
			break
		}
	}

	// Get patient details
	patients := make([]map[string]interface{}, 0, len(found.PatientIDs))
	for _, pid := range found.PatientIDs {
		if patient, ok := bg.GetPatientNode(pid); ok {
			patients = append(patients, map[string]interface{}{
				"id":         patient.ID,
				"name":       patient.Name,
				"id_card":    patient.IDCard,
				"visit_card": patient.VisitCard,
				"address":    patient.Address,
			})
		}
	}

	// Get visit details
	visits := make([]map[string]interface{}, 0, len(found.VisitIDs))
	for _, vid := range found.VisitIDs {
		if visit, ok := bg.GetVisitNode(vid); ok {
			visits = append(visits, map[string]interface{}{
				"id":          visit.ID,
				"patient_id":  visit.PatientID,
				"visit_date":  visit.VisitDate,
				"dept":        visit.Dept,
				"visit_type":  visit.VisitType,
			})
		}
	}

	response := map[string]interface{}{
		"community_id": found.ID,
		"patients":     patients,
		"visits":       visits,
	}

	if score != nil {
		response["score"] = score.Score
		response["high_risk_edges"] = score.HighRiskEdges
		response["pattern_types"] = score.PatternTypes
		response["edges"] = score.Edges
	}

	slog.Debug("Community detail retrieved", "community_id", communityID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	bg := s.graph
	s.mu.RUnlock()

	if bg == nil {
		slog.Warn("Stats requested but graph not loaded")
		writeJSONError(w, http.StatusBadRequest, "Graph not loaded", "Please upload a graph first using POST /api/graph/upload")
		return
	}

	stats := map[string]interface{}{
		"patient_count": bg.GetPatientCount(),
		"visit_count":   bg.GetVisitCount(),
		"edge_count":    bg.GetEdgeCount(),
	}

	slog.Debug("Stats retrieved", "patients", bg.GetPatientCount(), "visits", bg.GetVisitCount(), "edges", bg.GetEdgeCount())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) handleImpact(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	communities := s.communities
	scores := s.scores
	bg := s.graph
	s.mu.RUnlock()

	if communities == nil || bg == nil {
		slog.Warn("Impact requested but no detection results available")
		writeJSONError(w, http.StatusBadRequest, "No detection results", "Please run detection first using POST /api/detect")
		return
	}

	// Generate impact reports
	reports := detection.GenerateImpactSummary(communities, bg, scores)

	format := r.URL.Query().Get("format")
	if format == "csv" {
		csvData, err := detection.ExportImpactReportsToCSV(reports)
		if err != nil {
			slog.Error("Failed to export CSV", "error", err)
			writeJSONError(w, http.StatusInternalServerError, "Failed to export CSV", err.Error())
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		w.Write(csvData)
		return
	}

	slog.Debug("Impact reports generated", "count", len(reports))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"reports": reports,
		"total":   len(reports),
	})
}
