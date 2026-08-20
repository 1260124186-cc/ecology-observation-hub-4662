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
	region := request.URL.Query().Get("region")
	WriteJSON(writer, http.StatusOK, server.application.SitePickerRows(region))
}
