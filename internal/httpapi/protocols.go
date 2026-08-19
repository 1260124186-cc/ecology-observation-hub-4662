package httpapi

import (
	"net/http"

	"example.com/ecology-observation-hub/internal/service"
)

func (server *Server) handleHealth(writer http.ResponseWriter, request *http.Request) {
	WriteJSON(writer, http.StatusOK, map[string]string{"status": "healthy", "service": "ecology-observation-hub"})
}

func (server *Server) handleCreateProtocol(writer http.ResponseWriter, request *http.Request) {
	var input service.CreateProtocolInput
	DecodeAndWrite(writer, request, &input, server.application.CreateProtocol)
}

func (server *Server) handleListProtocols(writer http.ResponseWriter, request *http.Request) {
	WriteJSON(writer, http.StatusOK, server.application.ListActiveProtocols())
}
