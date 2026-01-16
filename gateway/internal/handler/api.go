package handler

import (
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gorilla/mux"
	"parser/shared/logger"
)

type Handler struct {
	orchestratorURL string
}

func NewHandler(orchestratorURL string) *Handler {
	return &Handler{orchestratorURL: orchestratorURL}
}

func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/health", h.Health).Methods("GET")

	// Статические файлы
	r.PathPrefix("/static/").Handler(
		http.StripPrefix("/static/", http.FileServer(http.Dir("/app/web/static"))),
	)

	// HTML страницы
	r.HandleFunc("/", h.ServeIndex)
	r.HandleFunc("/settings", h.ServeSettings)
	r.HandleFunc("/database", h.ServeDatabase)

	// endpoints для задач
	r.HandleFunc("/api/tasks", h.CreateTask).Methods("POST")
	r.HandleFunc("/api/tasks/{id}", h.GetTask).Methods("GET")

	// websocket
	r.PathPrefix("/ws/").HandlerFunc(h.ProxyToOrchestrator)

	// Прокси для остальных api вызовов
	r.PathPrefix("/api/").HandlerFunc(h.ProxyToOrchestrator)
}

// CreateTask - проксирует создание задачи в orchestrator (/api/jobs)
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	logger.Info("Gateway: CreateTask")

	targetURL := h.orchestratorURL + "/api/jobs"

	start := time.Now()
	resp, err := http.Post(targetURL, "application/json", r.Body)
	dur := time.Since(start)

	if err != nil {
		logger.ErrorMsg("Failed connect to orchestrator", err)
		http.Error(w, "Service error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	logger.InfoF("Gateway proxy - Orchestrator",
		logger.FieldF("method", r.Method),
		logger.FieldF("path", r.URL.Path),
		logger.FieldF("target", targetURL),
		logger.FieldF("status", resp.StatusCode),
		logger.FieldF("ms", dur.Milliseconds()),
	)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		logger.ErrorMsg("Failed copy orchestrator response", err)
	}
}

// GetTask - проксирует запрос статуса задачи (/api/jobs/{id})
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	targetURL := h.orchestratorURL + "/api/jobs/" + id

	start := time.Now()
	resp, err := http.Get(targetURL)
	dur := time.Since(start)
	if err != nil {
		logger.ErrorMsg("Failed connect to orchestrator", err)
		http.Error(w, "Service error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	logger.InfoF("Gateway proxy - Orchestrator",
		logger.FieldF("method", r.Method),
		logger.FieldF("path", r.URL.Path),
		logger.FieldF("target", targetURL),
		logger.FieldF("status", resp.StatusCode),
		logger.FieldF("ms", dur.Milliseconds()),
	)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		logger.ErrorMsg("Failed copy orchestrator response", err)
	}
}

// ProxyToOrchestrator - проксирует для прочих (/api/*)
func (h *Handler) ProxyToOrchestrator(w http.ResponseWriter, r *http.Request) {
	parsed, err := url.Parse(h.orchestratorURL)
	if err != nil {
		logger.ErrorMsg("Incorrect ORCHESTRATOR_URL", err)
		http.Error(w, "Incorrect ORCHESTRATOR_URL", http.StatusInternalServerError)
		return
	}

	start := time.Now()
	proxy := httputil.NewSingleHostReverseProxy(parsed)

	targetURL := h.orchestratorURL + r.URL.RequestURI()

	proxy.ModifyResponse = func(resp *http.Response) error {
		dur := time.Since(start)

		logger.InfoF("Gateway proxy - Orchestrator",
			logger.FieldF("method", r.Method),
			logger.FieldF("path", r.URL.Path),
			logger.FieldF("target", targetURL),
			logger.FieldF("status", resp.StatusCode),
			logger.FieldF("ms", dur.Milliseconds()),
		)
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, req *http.Request, e error) {
		logger.ErrorMsg("Error proxying to orchestrator", e)
		http.Error(w, "Error proxy", http.StatusBadGateway)
	}

	proxy.ServeHTTP(w, r)
}
