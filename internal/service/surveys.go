package service

import (
	"fmt"
	"strings"
	"time"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type StartSurveyInput struct {
	ProtocolID string `json:"protocol_id"`
	SiteID     string `json:"site_id"`
	Observer   string `json:"observer"`
}

type AddObservationInput struct {
	Metric     string    `json:"metric"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	CapturedAt time.Time `json:"captured_at"`
}

func (application *Application) StartSurvey(input StartSurveyInput) (model.Survey, error) {
	if strings.TrimSpace(input.Observer) == "" {
		return model.Survey{}, catalog.ValidationError{Message: "observer is required"}
	}
	protocol, err := application.FindProtocol(input.ProtocolID)
	if err != nil {
		return model.Survey{}, err
	}
	if protocol.State != model.ProtocolActive {
		return model.Survey{}, catalog.ValidationError{Message: "protocol is not active"}
	}
	site, err := application.FindSite(input.SiteID)
	if err != nil {
		return model.Survey{}, err
	}
	if site.State != model.SiteAvailable {
		return model.Survey{}, catalog.ValidationError{Message: "site is not available"}
	}
	survey, err := model.NewSurvey(application.SurveyID(), protocol.ID, site.ID, input.Observer, application.Now())
	if err != nil {
		return model.Survey{}, catalog.ValidationError{Message: err.Error()}
	}
	if err := survey.Start(application.Now()); err != nil {
		return model.Survey{}, err
	}
	if err := application.Store.SaveSurvey(survey); err != nil {
		return model.Survey{}, err
	}
	if err := application.appendEvent(model.EventSurveyStarted, survey.ID, "survey collecting at "+site.Name); err != nil {
		return model.Survey{}, err
	}
	return survey, nil
}

func (application *Application) AddObservation(surveyID string, input AddObservationInput) (model.Observation, error) {
	survey, err := application.Store.GetSurvey(strings.TrimSpace(surveyID))
	if err != nil {
		return model.Observation{}, err
	}
	if !survey.IsWritable() {
		return model.Observation{}, catalog.ValidationError{Message: "survey is not collecting"}
	}
	protocol, err := application.FindProtocol(survey.ProtocolID)
	if err != nil {
		return model.Observation{}, err
	}
	if !protocol.Requires(input.Metric) && strings.TrimSpace(input.Unit) == "" {
		return model.Observation{}, catalog.ValidationError{Message: "metric is not required by this protocol"}
	}
	captured := input.CapturedAt
	if captured.IsZero() {
		captured = application.Now()
	}
	observation, err := model.NewObservation(application.ObservationID(), survey.ID, input.Metric, input.Value, input.Unit, captured, application.Now())
	if err != nil {
		return model.Observation{}, catalog.ValidationError{Message: err.Error()}
	}
	if rules, exists := application.Rules[survey.ProtocolID]; exists {
		observation.Flag = rules.Evaluate(observation)
	}
	if err := application.Store.SaveObservation(observation); err != nil {
		return model.Observation{}, err
	}
	if err := application.appendEvent(model.EventObservationAdded, survey.ID, "observation added for "+observation.Metric); err != nil {
		return model.Observation{}, err
	}
	return observation, nil
}

func (application *Application) CompleteSurvey(surveyID string) (model.Survey, model.QualitySummary, error) {
	survey, err := application.Store.GetSurvey(strings.TrimSpace(surveyID))
	if err != nil {
		return model.Survey{}, model.QualitySummary{}, err
	}
	protocol, err := application.FindProtocol(survey.ProtocolID)
	if err != nil {
		return model.Survey{}, model.QualitySummary{}, err
	}
	summary := model.BuildQualitySummary(protocol, survey, application.Store.ListObservations(survey.ID))
	if !summary.Complete() {
		firstMissing := ""
		if len(summary.Missing) > 0 && summary.HasMissingMetric(summary.Missing[0]) {
			firstMissing = summary.Missing[0]
		}
		return model.Survey{}, summary, catalog.ValidationError{Message: fmt.Sprintf("survey cannot complete: first_missing=%s missing=%v review_required=%d", firstMissing, summary.Missing, summary.ReviewRequired)}
	}
	if err := survey.Complete(application.Now()); err != nil {
		return model.Survey{}, summary, err
	}
	if err := application.Store.UpdateSurvey(survey); err != nil {
		return model.Survey{}, summary, err
	}
	if err := application.appendEvent(model.EventSurveyCompleted, survey.ID, "survey completed with all required metrics"); err != nil {
		return model.Survey{}, summary, err
	}
	return survey, summary, nil
}

func (application *Application) SurveyQuality(surveyID string) (model.QualitySummary, error) {
	survey, err := application.Store.GetSurvey(strings.TrimSpace(surveyID))
	if err != nil {
		return model.QualitySummary{}, err
	}
	protocol, err := application.FindProtocol(survey.ProtocolID)
	if err != nil {
		return model.QualitySummary{}, err
	}
	return model.BuildQualitySummary(protocol, survey, application.Store.ListObservations(survey.ID)), nil
}

func (application *Application) ListCompletedSurveys(protocolID string) []model.Survey {
	return catalog.CompletedSurveys(application.Store, strings.TrimSpace(protocolID))
}

func (application *Application) appendEvent(kind model.EventKind, subjectID, detail string) error {
	event, err := model.NewEvent(application.EventID(), kind, subjectID, detail, application.Now())
	if err != nil {
		return err
	}
	return application.Store.SaveEvent(event)
}
