package catalog

import (
	"sort"

	"example.com/ecology-observation-hub/internal/model"
)

type EventCatalog interface {
	ListEvents(string) []model.Event
}

func CountEventsByKind(source EventCatalog, subjectID string) map[model.EventKind]int {
	counts := make(map[model.EventKind]int)
	for _, event := range source.ListEvents(subjectID) {
		counts[event.Kind]++
	}
	return counts
}

func LatestEvent(source EventCatalog, subjectID string) (model.Event, bool) {
	events := source.ListEvents(subjectID)
	if len(events) == 0 {
		return model.Event{}, false
	}
	return events[len(events)-1], true
}

func EventsOfKind(source EventCatalog, subjectID string, kind model.EventKind) []model.Event {
	events := source.ListEvents(subjectID)
	filtered := make([]model.Event, 0)
	for _, event := range events {
		if event.IsKind(kind) {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func CollectProtocolObservations(source SurveyCatalog, protocolID string) []model.Observation {
	surveys := source.ListSurveys(protocolID)
	observations := make([]model.Observation, 0)
	for _, survey := range surveys {
		observations = append(observations, source.ListObservations(survey.ID)...)
	}
	sort.Slice(observations, func(left, right int) bool { return observations[left].Captured.Before(observations[right].Captured) })
	return observations
}

func SurveysByState(source SurveyCatalog, protocolID string, state model.SurveyState) []model.Survey {
	surveys := source.ListSurveys(protocolID)
	filtered := make([]model.Survey, 0)
	for _, survey := range surveys {
		if survey.State == state {
			filtered = append(filtered, survey)
		}
	}
	return filtered
}

func SurveyIDs(source SurveyCatalog, protocolID string) []string {
	surveys := source.ListSurveys(protocolID)
	ids := make([]string, 0, len(surveys))
	for _, survey := range surveys {
		ids = append(ids, survey.ID)
	}
	sort.Strings(ids)
	return ids
}

func CurrentInsightSurveys(source SurveyCatalog, protocolID string) []model.Survey {
	result := make([]model.Survey, 0)
	for _, survey := range source.ListSurveys(protocolID) {
		if survey.CountsTowardCurrentInsights() {
			result = append(result, survey)
		}
	}
	return result
}

func ObservationsForSurveys(source SurveyCatalog, surveys []model.Survey) []model.Observation {
	observations := make([]model.Observation, 0)
	for _, survey := range surveys {
		observations = append(observations, source.ListObservations(survey.ID)...)
	}
	sort.Slice(observations, func(left, right int) bool { return observations[left].Captured.Before(observations[right].Captured) })
	return observations
}

func ObservationCountBySurveyState(source SurveyCatalog, protocolID string) map[model.SurveyState]int {
	counts := make(map[model.SurveyState]int)
	for _, survey := range source.ListSurveys(protocolID) {
		counts[survey.State] += len(source.ListObservations(survey.ID))
	}
	return counts
}
