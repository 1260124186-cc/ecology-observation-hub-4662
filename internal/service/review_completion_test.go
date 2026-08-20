package service_test

import (
	"testing"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/service"
)

func TestSurveyCannotCompleteWhenCapturedReadingNeedsReview(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	survey, err := application.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "review-check"})
	if err != nil {
		t.Fatal(err)
	}
	for _, reading := range []service.AddObservationInput{{Metric: "canopy_cover", Value: 140, Unit: "percent"}, {Metric: "plant_count", Value: 20, Unit: "count"}} {
		if _, err := application.AddObservation(survey.ID, reading); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := application.CompleteSurvey(survey.ID); err == nil {
		t.Fatal("expected a survey with a review-required reading to remain incomplete")
	}
}
