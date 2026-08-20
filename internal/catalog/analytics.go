package catalog

import (
	"sort"

	"example.com/ecology-observation-hub/internal/model"
)

type EventCatalog interface {
	ListEvents(string) []model.Event
}

func ProtocolScopedEvents(source EventCatalog, subjectID string) []model.Event {
	result := make([]model.Event, 0)
	for _, event := range source.ListEvents(subjectID) {
		if event.IsProtocolScoped() {
			result = append(result, event)
		}
	}
	return result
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

func EventsForProtocol(source EventCatalog, protocolID string, surveys SurveyCatalog) []model.Event {
	ids := make(map[string]struct{})
	for _, survey := range surveys.ListSurveys(protocolID) {
		ids[survey.ID] = struct{}{}
	}
	result := make([]model.Event, 0)
	for _, event := range ProtocolScopedEvents(source, "") {
		if _, ok := ids[event.SubjectID]; ok {
			result = append(result, event)
		}
	}
	return result
}

func EventsOfKinds(source EventCatalog, subjectID string, kinds ...model.EventKind) []model.Event {
	allowed := make(map[model.EventKind]struct{}, len(kinds))
	for _, kind := range kinds {
		allowed[kind] = struct{}{}
	}
	result := make([]model.Event, 0)
	for _, event := range source.ListEvents(subjectID) {
		if _, ok := allowed[event.Kind]; ok {
			result = append(result, event)
		}
	}
	return result
}

func EventSubjects(source EventCatalog, subjectID string, kind model.EventKind) []string {
	seen := make(map[string]struct{})
	for _, event := range EventsOfKind(source, subjectID, kind) {
		seen[event.SubjectID] = struct{}{}
	}
	result := make([]string, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func CountEventsForSubjects(source EventCatalog, subjects map[string]struct{}, kinds ...model.EventKind) map[model.EventKind]int {
	counts := make(map[model.EventKind]int)
	for _, event := range EventsOfKinds(source, "", kinds...) {
		if _, ok := subjects[event.SubjectID]; ok {
			counts[event.Kind]++
		}
	}
	return counts
}
