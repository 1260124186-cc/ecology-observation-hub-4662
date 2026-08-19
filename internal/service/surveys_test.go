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

func TestInsightsExcludeSamplesFromPausedSites(t *testing.T) {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	survey, err := application.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, observation := range []service.AddObservationInput{{Metric: "canopy_cover", Value: 55, Unit: "percent"}, {Metric: "plant_count", Value: 20, Unit: "count"}} {
		if _, err := application.AddObservation(survey.ID, observation); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := application.CompleteSurvey(survey.ID); err != nil {
		t.Fatal(err)
	}
	paused, err := model.NewSite("site-marsh", "marsh edge", "north", "wetland", nil, application.Now())
	if err != nil {
		t.Fatal(err)
	}
	paused.State = model.SitePaused
	if err := application.Store.SaveSite(paused); err != nil {
		t.Fatal(err)
	}
	pausedSurvey, err := model.NewSurvey("survey-paused", "protocol-forest", paused.ID, "test", application.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := pausedSurvey.Start(application.Now()); err != nil {
		t.Fatal(err)
	}
	if err := pausedSurvey.Complete(application.Now()); err != nil {
		t.Fatal(err)
	}
	if err := application.Store.SaveSurvey(pausedSurvey); err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct {
		metric, unit string
		value        float64
	}{{"canopy_cover", "percent", 55}, {"plant_count", "count", 20}} {
		observation, err := model.NewObservation("paused-"+input.metric, pausedSurvey.ID, input.metric, input.value, input.unit, application.Now(), application.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := application.Store.SaveObservation(observation); err != nil {
			t.Fatal(err)
		}
	}
	insights, err := application.Insights("protocol-forest")
	if err != nil {
		t.Fatal(err)
	}
	if insights.TotalSamples != 2 {
		t.Fatalf("paused-site samples inflated current insights: got %d, want 2", insights.TotalSamples)
	}
}
