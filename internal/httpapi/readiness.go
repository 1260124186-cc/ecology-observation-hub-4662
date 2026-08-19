package httpapi

import "net/http"

func (server *Server) handleReadiness(writer http.ResponseWriter, request *http.Request) {
	protocolID := request.URL.Query().Get("protocol_id")
	region := request.URL.Query().Get("region")
	WriteServiceResult(writer, http.StatusOK, func() (any, error) {
		return server.application.Readiness(protocolID, region)
	})
}

func (server *Server) handleReadinessEvents(writer http.ResponseWriter, request *http.Request) {
	protocolID := request.URL.Query().Get("protocol_id")
	WriteServiceResult(writer, http.StatusOK, func() (any, error) {
		return server.application.ReadinessEvents(protocolID)
	})
}
