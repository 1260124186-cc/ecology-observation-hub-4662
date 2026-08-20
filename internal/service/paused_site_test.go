package service_test

import (
	"testing"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/service"
)

func TestPausedSiteRejectsFurtherObservationsFromOpenSurvey(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	survey, err := application.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "pause-check"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.PauseSite("site-ridge"); err != nil {
		t.Fatal(err)
	}
	if _, err := application.AddObservation(survey.ID, service.AddObservationInput{Metric: "canopy_cover", Value: 48, Unit: "percent"}); err == nil {
		t.Fatal("expected a paused site to reject readings from an already open survey")
	}
}
