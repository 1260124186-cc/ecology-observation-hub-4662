package catalog

import "example.com/ecology-observation-hub/internal/model"

type SurveyCatalog interface {
	SaveSurvey(model.Survey) error
	GetSurvey(string) (model.Survey, error)
	UpdateSurvey(model.Survey) error
	ListSurveys(string) []model.Survey
	SaveObservation(model.Observation) error
	ListObservations(string) []model.Observation
}

func CompletedSurveys(source SurveyCatalog, protocolID string) []model.Survey {
	surveys := source.ListSurveys(protocolID)
	completed := make([]model.Survey, 0, len(surveys))
	for _, survey := range surveys {
		if survey.IsTerminal() || survey.State == model.SurveyCollecting {
			completed = append(completed, survey)
		}
	}
	return completed
}

func ObservationCount(source SurveyCatalog, surveyID string) int {
	return len(source.ListObservations(surveyID))
}
