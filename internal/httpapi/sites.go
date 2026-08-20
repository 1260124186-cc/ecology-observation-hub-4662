package httpapi

import (
	"net/http"

	"example.com/ecology-observation-hub/internal/service"
)

func (server *Server) handleCreateSite(writer http.ResponseWriter, request *http.Request) {
	var input service.CreateSiteInput
	DecodeAndWrite(writer, request, &input, server.application.CreateSite)
}

func (server *Server) handleListSites(writer http.ResponseWriter, request *http.Request) {
	WriteJSON(writer, http.StatusOK, server.application.ListAvailableSites(request.URL.Query().Get("region")))
}

func (server *Server) handlePauseSite(writer http.ResponseWriter, request *http.Request, siteID string) {
	WriteServiceResult(writer, http.StatusOK, func() (any, error) { return server.application.PauseSite(siteID) })
}
