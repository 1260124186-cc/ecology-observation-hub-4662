package service_test

import (
	"testing"
	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/service"
)

func TestSurveyRejectsMetricOutsideProtocolContract(t *testing.T) {
	app := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := app.SeedForestExample(); err != nil { t.Fatal(err) }
	survey, err := app.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "contract-check"})
	if err != nil { t.Fatal(err) }
	if _, err := app.AddObservation(survey.ID, service.AddObservationInput{Metric: "canopy_cover_peak", Value: 70, Unit: "percent"}); err == nil {
		t.Fatal("metric outside protocol contract must be rejected")
	}
}
