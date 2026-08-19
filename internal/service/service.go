package service

import (
	"sync/atomic"
	"time"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}

type IDGenerator struct {
	next atomic.Uint64
}

func (generator *IDGenerator) New(prefix string) string {
	value := generator.next.Add(1)
	return prefix + "-" + base36(value)
}

func base36(value uint64) string {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	if value == 0 {
		return "0"
	}
	encoded := make([]byte, 0, 12)
	for value > 0 {
		encoded = append(encoded, alphabet[value%36])
		value /= 36
	}
	for left, right := 0, len(encoded)-1; left < right; left, right = left+1, right-1 {
		encoded[left], encoded[right] = encoded[right], encoded[left]
	}
	return string(encoded)
}

type Application struct {
	Store *catalog.MemoryStore
	Clock Clock
	IDs   *IDGenerator
	Rules map[string]model.RuleSet
}

func NewApplication(store *catalog.MemoryStore, clock Clock) *Application {
	if store == nil {
		store = catalog.NewMemoryStore()
	}
	if clock == nil {
		clock = SystemClock{}
	}
	return &Application{Store: store, Clock: clock, IDs: &IDGenerator{}, Rules: make(map[string]model.RuleSet)}
}

func (application *Application) Now() time.Time {
	return application.Clock.Now().UTC()
}

func (application *Application) EventID() string {
	return application.IDs.New("event")
}

func (application *Application) ProtocolID() string {
	return application.IDs.New("protocol")
}

func (application *Application) SiteID() string {
	return application.IDs.New("site")
}

func (application *Application) SurveyID() string {
	return application.IDs.New("survey")
}

func (application *Application) ObservationID() string {
	return application.IDs.New("observation")
}
