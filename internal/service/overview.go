package service

import (
	"strings"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type Overview struct {
	ProtocolID       string `json:"protocol_id"`
	ProtocolName     string `json:"protocol_name"`
	AvailableSites   int    `json:"available_sites"`
	PlannedSurveys   int    `json:"planned_surveys"`
	CollectingSurvey int    `json:"collecting_surveys"`
	CompletedSurveys int    `json:"completed_surveys"`
	Observations     int    `json:"observations"`
}

func (application *Application) Overview(protocolID string) (Overview, error) {
	protocol, err := application.FindProtocol(strings.TrimSpace(protocolID))
	if err != nil {
		return Overview{}, err
	}
	overview := Overview{ProtocolID: protocol.ID, ProtocolName: protocol.Name, AvailableSites: len(catalog.AvailableSites(application.Store, ""))}
	for _, survey := range application.Store.ListSurveys(protocol.ID) {
		switch survey.State {
		case model.SurveyPlanned:
			overview.PlannedSurveys++
		case model.SurveyCollecting:
			overview.CollectingSurvey++
		case model.SurveyCompleted:
			overview.CompletedSurveys++
		}
		overview.Observations += catalog.ObservationCount(application.Store, survey.ID)
	}
	return overview, nil
}

func (application *Application) Events(subjectID string) []model.Event {
	return application.Store.ListEvents(strings.TrimSpace(subjectID))
}

func (application *Application) SeedForestExample() error {
	now := application.Now()
	protocol, err := model.NewProtocol("protocol-forest", "forest canopy watch", "forest", []string{"canopy_cover", "plant_count"}, now)
	if err != nil {
		return err
	}
	if err := protocol.Activate(now); err != nil {
		return err
	}
	if err := application.Store.SaveProtocol(protocol); err != nil {
		return err
	}
	site, err := model.NewSite("site-ridge", "ridge clearing", "north", "temperate forest", []string{"ridge", "oak"}, now)
	if err != nil {
		return err
	}
	if err := application.Store.SaveSite(site); err != nil {
		return err
	}
	rules := make([]model.MetricRule, 0, len(protocol.Metrics))
	for _, definition := range []struct {
		metric  string
		unit    string
		minimum float64
		maximum float64
	}{{"canopy_cover", "percent", 0, 100}, {"plant_count", "count", 0, 5000}} {
		rule, err := model.NewMetricRule(definition.metric, definition.unit, definition.minimum, definition.maximum)
		if err != nil {
			return err
		}
		rules = append(rules, rule)
	}
	set := model.RuleSet{ProtocolID: protocol.ID, Rules: rules}
	if err := set.ValidateFor(protocol); err != nil {
		return err
	}
	application.Rules[protocol.ID] = set
	return nil
}

func (application *Application) RunDemoCompleteSurvey() (model.Survey, model.QualitySummary, error) {
	survey, err := application.StartSurvey(StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "runtime-check"})
	if err != nil {
		return model.Survey{}, model.QualitySummary{}, err
	}
	if _, err := application.AddObservation(survey.ID, AddObservationInput{Metric: "canopy_cover", Value: 62, Unit: "percent", CapturedAt: application.Now()}); err != nil {
		return model.Survey{}, model.QualitySummary{}, err
	}
	if _, err := application.AddObservation(survey.ID, AddObservationInput{Metric: "plant_count", Value: 18, Unit: "count", CapturedAt: application.Now()}); err != nil {
		return model.Survey{}, model.QualitySummary{}, err
	}
	return application.CompleteSurvey(survey.ID)
}
