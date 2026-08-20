package service_test

import (
	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/service"
	"testing"
)

func TestInsightsExcludeObservationsFromCollectingSurveys(t *testing.T) {
	app := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := app.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	survey, err := app.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "field"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.AddObservation(survey.ID, service.AddObservationInput{Metric: "canopy_cover", Value: 60, Unit: "percent"}); err != nil {
		t.Fatal(err)
	}
	insights, err := app.Insights("protocol-forest")
	if err != nil {
		t.Fatal(err)
	}
	if insights.TotalSamples != 0 {
		t.Fatalf("expected collecting survey samples excluded, got %d", insights.TotalSamples)
	}
}
