package httpapi

import (
	"net/http"
	"strings"

	"example.com/ecology-observation-hub/internal/service"
)

type Server struct {
	application *service.Application
	mux         *http.ServeMux
}

func NewServer(application *service.Application) *Server {
	server := &Server{application: application, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (server *Server) Handler() http.Handler {
	return WithRecovery(WithMethodGuard(WithRequestLog(server.mux)))
}

func (server *Server) routes() {
	server.mux.HandleFunc("GET /health", server.handleHealth)
	server.mux.HandleFunc("POST /protocols", server.handleCreateProtocol)
	server.mux.HandleFunc("GET /protocols", server.handleListProtocols)
	server.mux.HandleFunc("POST /sites", server.handleCreateSite)
	server.mux.HandleFunc("GET /sites", server.handleListSites)
	server.mux.HandleFunc("POST /surveys", server.handleStartSurvey)
	server.mux.HandleFunc("GET /overview", server.handleOverview)
	server.mux.HandleFunc("GET /insights", server.handleInsights)
	server.mux.HandleFunc("GET /protocol-events", server.handleProtocolEvents)
	server.mux.HandleFunc("GET /readiness", server.handleReadiness)
	server.mux.HandleFunc("GET /readiness-events", server.handleReadinessEvents)
	server.mux.HandleFunc("GET /events", server.handleEvents)
	server.mux.HandleFunc("POST /demo/complete-survey", server.handleDemoSurvey)
	server.mux.HandleFunc("POST /surveys/", server.handleSurveyAction)
	server.mux.HandleFunc("GET /surveys/", server.handleSurveyAction)
}

func (server *Server) handleSurveyAction(writer http.ResponseWriter, request *http.Request) {
	path := strings.TrimPrefix(request.URL.Path, "/surveys/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[0] == "" {
		WriteJSON(writer, http.StatusNotFound, ErrorResponse{Error: "survey route not found"})
		return
	}
	switch parts[1] {
	case "observations":
		if request.Method != surveyActionMethod("observations") {
			WriteMethodNotAllowed(writer, surveyActionMethod("observations"))
			return
		}
		server.handleAddObservation(writer, request, parts[0])
	case "complete":
		if request.Method != surveyActionMethod("complete") {
			WriteMethodNotAllowed(writer, surveyActionMethod("complete"))
			return
		}
		server.handleCompleteSurvey(writer, request, parts[0])
	case "quality":
		if request.Method != surveyActionMethod("quality") {
			WriteMethodNotAllowed(writer, surveyActionMethod("quality"))
			return
		}
		server.handleSurveyQuality(writer, request, parts[0])
	default:
		WriteJSON(writer, http.StatusNotFound, ErrorResponse{Error: "survey action not found"})
	}
}
