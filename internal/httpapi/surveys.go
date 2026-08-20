package httpapi

import (
	"net/http"

	"example.com/ecology-observation-hub/internal/service"
)

func (server *Server) handleStartSurvey(writer http.ResponseWriter, request *http.Request) {
	var input service.StartSurveyInput
	DecodeAndWrite(writer, request, &input, server.application.StartSurvey)
}

func (server *Server) handleAddObservation(writer http.ResponseWriter, request *http.Request, surveyID string) {
	var input service.AddObservationInput
	if err := DecodeJSON(request, &input); err != nil {
		WriteError(writer, err)
		return
	}
	observation, err := server.application.AddObservation(surveyID, input)
	if err != nil {
		WriteError(writer, err)
		return
	}
	WriteJSON(writer, http.StatusCreated, observation)
}

func (server *Server) handleCompleteSurvey(writer http.ResponseWriter, request *http.Request, surveyID string) {
	survey, summary, err := server.application.CompleteSurvey(surveyID)
	if err != nil {
		WriteError(writer, err)
		return
	}
	writeCompletedSurvey(writer, survey, summary)
}

func writeCompletedSurvey(writer http.ResponseWriter, survey any, summary any) {
	WriteJSON(writer, http.StatusOK, map[string]any{"survey": survey, "quality": summary})
}

func (server *Server) handleSurveyQuality(writer http.ResponseWriter, request *http.Request, surveyID string) {
	summary, err := server.application.SurveyQuality(surveyID)
	if err != nil {
		WriteError(writer, err)
		return
	}
	WriteJSON(writer, http.StatusOK, summary)
}

func (server *Server) handleDemoSurvey(writer http.ResponseWriter, request *http.Request) {
	survey, summary, err := server.application.RunDemoCompleteSurvey()
	if err != nil {
		WriteError(writer, err)
		return
	}
	WriteJSON(writer, http.StatusOK, map[string]any{"survey": survey, "quality": summary})
}
