package service_test

import (
	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
	"example.com/ecology-observation-hub/internal/service"
	"testing"
)

func TestProtocolEventCountsOnlyIncludeRequestedProtocol(t *testing.T) {
	app := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := app.SeedForestExample(); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateCompletedForestSample("forest-observer"); err != nil {
		t.Fatal(err)
	}
	wetlandProtocol, err := app.CreateProtocol(service.CreateProtocolInput{Name: "wetland protocol", Theme: "wetland", Metrics: []string{"water_level"}})
	if err != nil {
		t.Fatal(err)
	}
	wetlandSite, err := app.CreateSite(service.CreateSiteInput{Name: "marsh edge", Region: "north", Habitat: "wetland", Tags: []string{"marsh"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.StartSurvey(service.StartSurveyInput{ProtocolID: wetlandProtocol.ID, SiteID: wetlandSite.ID, Observer: "wetland-observer"}); err != nil {
		t.Fatal(err)
	}
	counts, err := app.ProtocolEventCounts("protocol-forest")
	if err != nil {
		t.Fatal(err)
	}
	if counts[model.EventSurveyStarted] != 1 {
		t.Fatalf("protocol event counts include events outside requested protocol: %#v", counts)
	}
}
