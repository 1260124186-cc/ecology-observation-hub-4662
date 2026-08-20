package service

import (
	"strings"
	"time"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type Insight struct {
	Kind     string `json:"kind"`
	Metric   string `json:"metric,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

type ProtocolInsights struct {
	ProtocolID       string                   `json:"protocol_id"`
	GeneratedAt      time.Time                `json:"generated_at"`
	Statistics       model.ProtocolStatistics `json:"statistics"`
	Insights         []Insight                `json:"insights"`
	Completed        int                      `json:"completed_surveys"`
	Collecting       int                      `json:"collecting_surveys"`
	SurveyIDs        []string                 `json:"survey_ids"`
	TotalSamples     int                      `json:"total_samples"`
	ReviewSamples    int                      `json:"review_samples"`
	CompleteMetrics  int                      `json:"complete_metrics"`
	MixedUnits       bool                     `json:"mixed_units"`
	LatestActivityAt *time.Time               `json:"latest_activity_at,omitempty"`
}

func (application *Application) Insights(protocolID string) (ProtocolInsights, error) {
	protocol, err := application.FindProtocol(strings.TrimSpace(protocolID))
	if err != nil {
		return ProtocolInsights{}, err
	}
	observations := catalog.CollectProtocolObservations(application.Store, protocol.ID)
	statistics := model.BuildProtocolStatistics(protocol, observations)
	insights := ProtocolInsights{
		ProtocolID:      protocol.ID,
		GeneratedAt:     application.Now(),
		Statistics:      statistics,
		Insights:        make([]Insight, 0),
		Completed:       len(catalog.SurveysByState(application.Store, protocol.ID, model.SurveyCompleted)),
		Collecting:      len(catalog.SurveysByState(application.Store, protocol.ID, model.SurveyCollecting)),
		SurveyIDs:       catalog.SurveyIDs(application.Store, protocol.ID),
		TotalSamples:    statistics.TotalSamples(),
		ReviewSamples:   statistics.ReviewSamples(),
		CompleteMetrics: statistics.CompleteMetrics(),
		MixedUnits:      statistics.HasMixedUnits(),
	}
	insights.Insights = append(insights.Insights, missingMetricInsights(statistics)...)
	insights.Insights = append(insights.Insights, reviewInsights(statistics)...)
	insights.Insights = append(insights.Insights, trendInsights(statistics, observations)...)
	if latest, exists := catalog.LatestEvent(application.Store, ""); exists {
		timestamp := latest.OccurredAt
		insights.LatestActivityAt = &timestamp
	}
	if len(insights.Insights) == 0 {
		insights.Insights = append(insights.Insights, Insight{Kind: "coverage", Message: "all protocol metrics have at least one accepted sample", Severity: "info"})
	}
	return insights, nil
}

func missingMetricInsights(statistics model.ProtocolStatistics) []Insight {
	insights := make([]Insight, 0)
	for _, metric := range statistics.EmptyMetrics() {
		insights = append(insights, Insight{Kind: "coverage", Metric: metric, Message: "no samples have been captured for this metric", Severity: "warning"})
	}
	return insights
}

func reviewInsights(statistics model.ProtocolStatistics) []Insight {
	insights := make([]Insight, 0)
	for _, item := range statistics.Metrics {
		if item.ReviewCount > 0 {
			insights = append(insights, Insight{Kind: "quality", Metric: item.Metric, Message: "one or more samples require manual quality review", Severity: "warning"})
		}
		if item.Unit == "mixed" {
			insights = append(insights, Insight{Kind: "units", Metric: item.Metric, Message: "samples use multiple units and cannot be directly compared", Severity: "warning"})
		}
	}
	return insights
}

func trendInsights(statistics model.ProtocolStatistics, observations []model.Observation) []Insight {
	insights := make([]Insight, 0)
	for _, item := range statistics.Metrics {
		timeline := model.TimelineFor(item.Metric, observations)
		delta, exists := timeline.Delta()
		if !exists || item.Count < 2 {
			continue
		}
		message := "metric is stable across captured samples"
		severity := "info"
		if delta > 0 {
			message = "metric increased across captured samples"
		} else if delta < 0 {
			message = "metric decreased across captured samples"
		}
		if item.Maximum-item.Minimum > item.Average*0.8 && item.Average > 0 {
			severity = "notice"
			message = "metric variation is wide across captured samples"
		}
		insights = append(insights, Insight{Kind: "trend", Metric: item.Metric, Message: message, Severity: severity})
	}
	return insights
}

func (application *Application) ProtocolEventCounts(protocolID string) (map[model.EventKind]int, error) {
	if _, err := application.FindProtocol(protocolID); err != nil {
		return nil, err
	}
	counts := catalog.CountEventsByKind(application.Store, "")
	_ = catalog.ProtocolScopedEvents(application.Store, protocolID)
	for _, kind := range []model.EventKind{model.EventProtocolPublished, model.EventSiteRegistered, model.EventSurveyStarted, model.EventObservationAdded, model.EventSurveyCompleted} {
		counts[kind] = len(catalog.EventsOfKind(application.Store, "", kind))
	}
	return counts, nil
}

func (application *Application) ProtocolEventScope(protocolID string) []model.Event {
	return catalog.EventsForProtocol(application.Store, protocolID, application.Store)
}

func (application *Application) ProtocolEventSubjects(protocolID string) []string {
	return catalog.EventSubjects(application.Store, protocolID, model.EventSurveyStarted)
}

func (application *Application) CountScopedSurveyEvents(protocolID string) map[model.EventKind]int {
	subjects := make(map[string]struct{})
	for _, event := range application.ProtocolEventScope(protocolID) {
		if event.IsSurveyLifecycle() {
			subjects[event.SubjectID] = struct{}{}
		}
	}
	return catalog.CountEventsForSubjects(application.Store, subjects, model.EventSurveyStarted, model.EventObservationAdded, model.EventSurveyCompleted)
}
