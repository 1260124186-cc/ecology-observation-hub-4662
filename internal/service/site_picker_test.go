package service_test

import (
	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
	"example.com/ecology-observation-hub/internal/service"
	"testing"
)

func TestPausedSitesDoNotAppearInAvailableSitePicker(t *testing.T) {
	app := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	available, _ := model.NewSite("site-open", "open ridge", "north", "forest", []string{"ridge"}, app.Now())
	paused, _ := model.NewSite("site-paused", "paused marsh", "north", "wetland", []string{"marsh"}, app.Now())
	paused.State = model.SitePaused
	if err := app.Store.SaveSite(available); err != nil {
		t.Fatal(err)
	}
	if err := app.Store.SaveSite(paused); err != nil {
		t.Fatal(err)
	}
	rows := app.SitePickerRows("north")
	if len(rows) != 1 || rows[0]["id"] != "site-open" {
		t.Fatalf("expected only available site, got %#v", rows)
	}
}
