package httpapi

import "net/http"

func (server *Server) handleInsights(writer http.ResponseWriter, request *http.Request) {
	// protocol_id is the public scope for both insights and event counts.
	protocolID := request.URL.Query().Get("protocol_id")
	WriteServiceResult(writer, http.StatusOK, func() (any, error) { return server.application.Insights(protocolID) })
}

func (server *Server) handleProtocolEvents(writer http.ResponseWriter, request *http.Request) {
	protocolID := request.URL.Query().Get("protocol_id")
	WriteServiceResult(writer, http.StatusOK, func() (any, error) { return server.application.ProtocolEventCounts(protocolID) })
}
