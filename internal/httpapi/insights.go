package httpapi

import (
	"net/http"
	"strings"
)

func (server *Server) handleInsights(writer http.ResponseWriter, request *http.Request) {
	protocolID := request.URL.Query().Get("protocol_id")
	WriteServiceResult(writer, http.StatusOK, func() (any, error) { return server.application.Insights(protocolID) })
}

func (server *Server) handleProtocolEvents(writer http.ResponseWriter, request *http.Request) {
	RequireQueryMethod(writer, request, func() {
		protocolID := strings.TrimSpace(request.URL.Query().Get("protocol_id"))
		WriteServiceResult(writer, http.StatusOK, func() (any, error) { return server.application.ProtocolEventCounts(protocolID) })
	})
}
