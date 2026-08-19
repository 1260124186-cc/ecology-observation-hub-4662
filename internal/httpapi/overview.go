package httpapi

import "net/http"

func (server *Server) handleOverview(writer http.ResponseWriter, request *http.Request) {
	protocolID := request.URL.Query().Get("protocol_id")
	WriteServiceResult(writer, http.StatusOK, func() (any, error) { return server.application.Overview(protocolID) })
}

func (server *Server) handleEvents(writer http.ResponseWriter, request *http.Request) {
	WriteJSON(writer, http.StatusOK, server.application.Events(request.URL.Query().Get("subject_id")))
}
