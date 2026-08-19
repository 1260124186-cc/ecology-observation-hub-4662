package service

import (
	"example.com/ecology-observation-hub/internal/model"
)

type SeedSummary struct {
	ProtocolID string `json:"protocol_id"`
	SiteID     string `json:"site_id"`
	SurveyID   string `json:"survey_id"`
	Completed  bool   `json:"completed"`
}

func (application *Application) CreateCompletedForestSample(observer string) (SeedSummary, error) {
	survey, err := application.StartSurvey(StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: observer})
	if err != nil {
		return SeedSummary{}, err
	}
	entries := []AddObservationInput{
		{Metric: "canopy_cover", Value: 62, Unit: "percent", CapturedAt: application.Now()},
		{Metric: "plant_count", Value: 18, Unit: "count", CapturedAt: application.Now()},
	}
	for _, entry := range entries {
		if _, err := application.AddObservation(survey.ID, entry); err != nil {
			return SeedSummary{}, err
		}
	}
	completed, _, err := application.CompleteSurvey(survey.ID)
	if err != nil {
		return SeedSummary{}, err
	}
	return SeedSummary{ProtocolID: completed.ProtocolID, SiteID: completed.SiteID, SurveyID: completed.ID, Completed: completed.State == model.SurveyCompleted}, nil
}

func (application *Application) EnsureForestSample() (SeedSummary, error) {
	completed := application.ListCompletedSurveys("protocol-forest")
	if len(completed) > 0 {
		latest := completed[len(completed)-1]
		return SeedSummary{ProtocolID: latest.ProtocolID, SiteID: latest.SiteID, SurveyID: latest.ID, Completed: true}, nil
	}
	return application.CreateCompletedForestSample("seed")
}
