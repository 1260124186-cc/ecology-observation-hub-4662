package model

import (
	"fmt"
	"strings"
	"time"
)

type EventKind string

const (
	EventProtocolPublished EventKind = "protocol.published"
	EventSiteRegistered    EventKind = "site.registered"
	EventSurveyStarted     EventKind = "survey.started"
	EventObservationAdded  EventKind = "observation.added"
	EventSurveyCompleted   EventKind = "survey.completed"
)

type Event struct {
	ID         string    `json:"id"`
	Kind       EventKind `json:"kind"`
	SubjectID  string    `json:"subject_id"`
	OccurredAt time.Time `json:"occurred_at"`
	Detail     string    `json:"detail"`
}

func NewEvent(id string, kind EventKind, subjectID, detail string, now time.Time) (Event, error) {
	event := Event{ID: strings.TrimSpace(id), Kind: kind, SubjectID: strings.TrimSpace(subjectID), Detail: strings.TrimSpace(detail), OccurredAt: now.UTC()}
	if err := event.Validate(); err != nil {
		return Event{}, err
	}
	return event, nil
}

func (event Event) Validate() error {
	if event.ID == "" {
		return fmt.Errorf("event id is required")
	}
	if event.Kind == "" {
		return fmt.Errorf("event kind is required")
	}
	if event.SubjectID == "" {
		return fmt.Errorf("event subject id is required")
	}
	if event.OccurredAt.IsZero() {
		return fmt.Errorf("event timestamp is required")
	}
	return nil
}

func (event Event) IsFor(subjectID string) bool {
	return event.SubjectID == strings.TrimSpace(subjectID)
}

func (event Event) IsKind(kind EventKind) bool {
	return event.Kind == kind
}

func (event Event) IsProtocolScoped() bool {
	return event.Kind == EventProtocolPublished || event.Kind == EventSurveyStarted || event.Kind == EventObservationAdded || event.Kind == EventSurveyCompleted
}

func (event Event) ScopeLabel() string {
	if event.IsProtocolScoped() {
		return "protocol"
	}
	return "global"
}

func (event Event) IsSurveyLifecycle() bool {
	switch event.Kind {
	case EventSurveyStarted, EventObservationAdded, EventSurveyCompleted:
		return true
	default:
		return false
	}
}

func (event Event) ScopeKey() string {
	if event.IsProtocolScoped() {
		return event.SubjectID
	}
	return "global"
}

func (event Event) Describes(kind EventKind, subjectID string) bool {
	return event.IsKind(kind) && event.IsFor(subjectID)
}
