package service_test

import (
	"testing"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
	"example.com/ecology-observation-hub/internal/service"
)

func TestSurveyNeedsAllProtocolMetrics(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	survey, err := application.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.AddObservation(survey.ID, service.AddObservationInput{Metric: "canopy_cover", Value: 48, Unit: "percent"}); err != nil {
		t.Fatal(err)
	}
	_, summary, err := application.CompleteSurvey(survey.ID)
	if err == nil || !summary.HasMissingMetric("plant_count") {
		t.Fatalf("expected incomplete survey, summary=%+v err=%v", summary, err)
	}
}

func TestSurveyCompletesWithRequiredMetrics(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	survey, err := application.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		metric, unit string
		value        float64
	}{{"canopy_cover", "percent", 55}, {"plant_count", "count", 20}} {
		if _, err := application.AddObservation(survey.ID, service.AddObservationInput{Metric: item.metric, Unit: item.unit, Value: item.value}); err != nil {
			t.Fatal(err)
		}
	}
	completed, summary, err := application.CompleteSurvey(survey.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != model.SurveyCompleted || !summary.Complete() {
		t.Fatalf("unexpected completion: survey=%+v summary=%+v", completed, summary)
	}
}
