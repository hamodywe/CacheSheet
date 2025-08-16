package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/hamodywe/CacheSheet/internal/types"
)

// Server represents the HTTP server with in-memory cache
type Server struct {
	provider        types.Provider
	data            []types.Row
	dataMutex       sync.RWMutex
	refreshInterval time.Duration
	stopChan        chan struct{}
}

// NewServer creates a new server instance
func NewServer(provider types.Provider, refreshInterval time.Duration) *Server {
	return &Server{
		provider:        provider,
		data:            []types.Row{},
		refreshInterval: refreshInterval,
		stopChan:        make(chan struct{}),
	}
}

// LoadInitialData loads data from the provider initially
func (s *Server) LoadInitialData() error {
	data, err := s.provider.FetchData()
	if err != nil {
		return fmt.Errorf("failed to load initial data: %w", err)
	}

	s.dataMutex.Lock()
	s.data = data
	s.dataMutex.Unlock()

	log.Printf("Loaded %d rows from %s", len(data), s.provider.GetProviderName())
	return nil
}

// StartBackgroundRefresh starts the background data refresh goroutine
func (s *Server) StartBackgroundRefresh() {
	go func() {
		ticker := time.NewTicker(s.refreshInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.refreshData()
			case <-s.stopChan:
				return
			}
		}
	}()
}

// refreshData refreshes the in-memory cache from the provider
func (s *Server) refreshData() {
	data, err := s.provider.FetchData()
	if err != nil {
		log.Printf("Failed to refresh data: %v", err)
		return
	}

	s.dataMutex.Lock()
	s.data = data
	s.dataMutex.Unlock()

	log.Printf("Data refreshed, %d rows loaded", len(data))
}

// Stop stops the background refresh goroutine
func (s *Server) Stop() {
	close(s.stopChan)
}

// SetupRoutes configures the HTTP routes
func (s *Server) SetupRoutes() http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Routes
	r.Get("/rows", s.getAllRows)
	r.Get("/rows/{id}", s.getRowByID)
	r.Post("/rows", s.addRow)
	r.Put("/rows/{id}", s.updateRow)

	// Health check endpoint
	r.Get("/health", s.healthCheck)

	return r
}

// getAllRows returns all rows from the in-memory cache
func (s *Server) getAllRows(w http.ResponseWriter, r *http.Request) {
	s.dataMutex.RLock()
	data := make([]types.Row, len(s.data))
	copy(data, s.data)
	s.dataMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"count":   len(data),
		"data":    data,
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// getRowByID returns a single row by its index
func (s *Server) getRowByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid row ID", http.StatusBadRequest)
		return
	}

	s.dataMutex.RLock()
	defer s.dataMutex.RUnlock()

	if id < 0 || id >= len(s.data) {
		http.Error(w, "Row not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    s.data[id],
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// addRow adds a new row to the cache and asynchronously updates the provider
func (s *Server) addRow(w http.ResponseWriter, r *http.Request) {
	var newRow types.Row
	if err := json.NewDecoder(r.Body).Decode(&newRow); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Add to in-memory cache immediately
	s.dataMutex.Lock()
	s.data = append(s.data, newRow)
	newIndex := len(s.data) - 1
	s.dataMutex.Unlock()

	// Asynchronously update the provider
	go func() {
		if err := s.provider.AddRow(newRow); err != nil {
			log.Printf("Failed to add row to provider: %v", err)
		} else {
			log.Printf("Successfully added row to %s", s.provider.GetProviderName())
		}
	}()

	// Respond immediately with success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Row added successfully",
		"index":   newIndex,
	})
}

// updateRow updates an existing row in the cache and asynchronously updates the provider
func (s *Server) updateRow(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid row ID", http.StatusBadRequest)
		return
	}

	var updatedRow types.Row
	if err := json.NewDecoder(r.Body).Decode(&updatedRow); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Update in-memory cache immediately
	s.dataMutex.Lock()
	if id < 0 || id >= len(s.data) {
		s.dataMutex.Unlock()
		http.Error(w, "Row not found", http.StatusNotFound)
		return
	}
	s.data[id] = updatedRow
	s.dataMutex.Unlock()

	// Asynchronously update the provider
	go func() {
		if err := s.provider.UpdateRow(id, updatedRow); err != nil {
			log.Printf("Failed to update row in provider: %v", err)
		} else {
			log.Printf("Successfully updated row in %s", s.provider.GetProviderName())
		}
	}()

	// Respond immediately with success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Row updated successfully",
	})
}

// healthCheck returns the health status of the server
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	s.dataMutex.RLock()
	rowCount := len(s.data)
	s.dataMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"status":   "healthy",
		"provider": s.provider.GetProviderName(),
		"rows":     rowCount,
	})
}

// Start starts the HTTP server
func (s *Server) Start(port int) error {
	router := s.SetupRoutes()

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	log.Printf("Starting server on port %d", port)
	log.Printf("API endpoints:")
	log.Printf("  GET    /health       - Health check")
	log.Printf("  GET    /rows         - Get all rows")
	log.Printf("  GET    /rows/{id}    - Get row by index")
	log.Printf("  POST   /rows         - Add new row")
	log.Printf("  PUT    /rows/{id}    - Update row by index")

	return server.ListenAndServe()
}
