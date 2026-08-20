package catalog

import (
	"sort"
	"sync"

	"example.com/ecology-observation-hub/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	protocols    map[string]model.Protocol
	sites        map[string]model.Site
	surveys      map[string]model.Survey
	observations map[string][]model.Observation
	events       []model.Event
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{protocols: make(map[string]model.Protocol), sites: make(map[string]model.Site), surveys: make(map[string]model.Survey), observations: make(map[string][]model.Observation), events: make([]model.Event, 0)}
}

func (store *MemoryStore) SaveProtocol(protocol model.Protocol) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.protocols[protocol.ID]; exists {
		return ErrConflict
	}
	store.protocols[protocol.ID] = protocol
	return nil
}

func (store *MemoryStore) GetProtocol(id string) (model.Protocol, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	protocol, exists := store.protocols[id]
	if !exists {
		return model.Protocol{}, ErrNotFound
	}
	return protocol, nil
}

func (store *MemoryStore) ListProtocols() []model.Protocol {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]model.Protocol, 0, len(store.protocols))
	for _, protocol := range store.protocols {
		result = append(result, protocol)
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}

func (store *MemoryStore) SaveSite(site model.Site) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.sites[site.ID]; exists {
		return ErrConflict
	}
	store.sites[site.ID] = site
	return nil
}

func (store *MemoryStore) GetSite(id string) (model.Site, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	site, exists := store.sites[id]
	if !exists {
		return model.Site{}, ErrNotFound
	}
	return site, nil
}

func (store *MemoryStore) UpdateSite(site model.Site) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.sites[site.ID]; !exists {
		return ErrNotFound
	}
	store.sites[site.ID] = site
	return nil
}

func (store *MemoryStore) ListSites() []model.Site {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]model.Site, 0, len(store.sites))
	for _, site := range store.sites {
		result = append(result, site)
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}

func (store *MemoryStore) SaveSurvey(survey model.Survey) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.surveys[survey.ID]; exists {
		return ErrConflict
	}
	store.surveys[survey.ID] = survey
	return nil
}

func (store *MemoryStore) GetSurvey(id string) (model.Survey, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	survey, exists := store.surveys[id]
	if !exists {
		return model.Survey{}, ErrNotFound
	}
	return survey, nil
}

func (store *MemoryStore) UpdateSurvey(survey model.Survey) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.surveys[survey.ID]; !exists {
		return ErrNotFound
	}
	store.surveys[survey.ID] = survey
	return nil
}

func (store *MemoryStore) ListSurveys(protocolID string) []model.Survey {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]model.Survey, 0)
	for _, survey := range store.surveys {
		if protocolID == "" || survey.ProtocolID == protocolID {
			result = append(result, survey)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}

func (store *MemoryStore) SaveObservation(observation model.Observation) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, existing := range store.observations[observation.SurveyID] {
		if existing.Metric == observation.Metric {
			return ErrConflict
		}
	}
	store.observations[observation.SurveyID] = append(store.observations[observation.SurveyID], observation)
	return nil
}

func (store *MemoryStore) ListObservations(surveyID string) []model.Observation {
	store.mu.RLock()
	defer store.mu.RUnlock()
	stored := store.observations[surveyID]
	result := make([]model.Observation, len(stored))
	copy(result, stored)
	sort.Slice(result, func(left, right int) bool { return result[left].Metric < result[right].Metric })
	return result
}

func (store *MemoryStore) SaveEvent(event model.Event) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.events = append(store.events, event)
	return nil
}

func (store *MemoryStore) ListEvents(subjectID string) []model.Event {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]model.Event, 0)
	for _, event := range store.events {
		if subjectID == "" || event.IsFor(subjectID) {
			result = append(result, event)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].OccurredAt.Before(result[right].OccurredAt) })
	return result
}
