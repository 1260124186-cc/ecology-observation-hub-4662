package service_test

import (
	"testing"
	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/service"
)

func TestOverviewKeepsCollectingSurveyOutOfCompletedCount(t *testing.T) {
	app := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := app.SeedForestExample(); err != nil { t.Fatal(err) }
	if _, err := app.StartSurvey(service.StartSurveyInput{ProtocolID: "protocol-forest", SiteID: "site-ridge", Observer: "state-check"}); err != nil { t.Fatal(err) }
	overview, err := app.Overview("protocol-forest")
	if err != nil { t.Fatal(err) }
	if overview.CompletedSurveys != 0 || overview.CollectingSurvey != 1 { t.Fatalf("collecting session was counted incorrectly: %+v", overview) }
}
