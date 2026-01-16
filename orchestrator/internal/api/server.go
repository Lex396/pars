package api

import (
	"context"
	"net/http"

	"github.com/gorilla/mux"

	"parser/orchestrator/internal/api/websocket"
	"parser/orchestrator/internal/app"
	sharedLogger "parser/shared/logger"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(port string, service *app.Service, wsHub *websocket.Hub) *Server {
	r := mux.NewRouter()
	r.Use(AccessLog)

	handler := NewHandler(service, wsHub)

	// REST
	r.HandleFunc("/api/jobs", handler.CreateJob).Methods("POST")
	r.HandleFunc("/api/jobs/{id}", handler.GetJobStatus).Methods("GET")

	// websocket
	r.HandleFunc("/ws/jobs/{id}", handler.WebSocketJob)

	// process
	r.HandleFunc("/api/process", handler.ProcessData).Methods("POST")
	r.HandleFunc("/api/processNumber", handler.ProcessNumber).Methods("POST")

	// settings
	r.HandleFunc("/api/settings/sites", handler.GetSites).Methods("GET")
	r.HandleFunc("/api/settings/brands", handler.GetBrands).Methods("GET")
	r.HandleFunc("/api/settings/site", handler.SaveSiteSettings).Methods("POST")
	r.HandleFunc("/api/settings/site/{id}", handler.GetSite).Methods("GET")
	r.HandleFunc("/api/settings/site/{id}", handler.UpdateSite).Methods("PUT")
	r.HandleFunc("/api/settings/site/{id}", handler.DeleteSite).Methods("DELETE")
	r.HandleFunc("/api/settings/commands", handler.GetCommands).Methods("GET")

	// database
	r.HandleFunc("/api/database/tables", handler.GetTables).Methods("GET")
	r.HandleFunc("/api/database/{table}", handler.GetTableData).Methods("GET")
	r.HandleFunc("/api/database/{table}", handler.AddTableRecord).Methods("POST")
	r.HandleFunc("/api/database/{table}/{id}", handler.UpdateTableRecord).Methods("PUT")
	r.HandleFunc("/api/database/{table}/{id}", handler.DeleteTableRecord).Methods("DELETE")
	r.HandleFunc("/api/database/{table}/filter", handler.FilterTableData).Methods("POST")

	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: r,
		},
	}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	sharedLogger.Log.Info().Msg("HTTP server shutting down...")
	return s.httpServer.Shutdown(ctx)
}
