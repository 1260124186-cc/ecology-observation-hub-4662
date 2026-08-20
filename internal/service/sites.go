package service

import (
	"strings"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type CreateSiteInput struct {
	Name    string   `json:"name"`
	Region  string   `json:"region"`
	Habitat string   `json:"habitat"`
	Tags    []string `json:"tags"`
}

func (application *Application) CreateSite(input CreateSiteInput) (model.Site, error) {
	if err := validateSiteInput(input); err != nil {
		return model.Site{}, err
	}
	site, err := model.NewSite(application.SiteID(), input.Name, input.Region, input.Habitat, input.Tags, application.Now())
	if err != nil {
		return model.Site{}, catalog.ValidationError{Message: err.Error()}
	}
	if err := application.Store.SaveSite(site); err != nil {
		return model.Site{}, err
	}
	event, err := model.NewEvent(application.EventID(), model.EventSiteRegistered, site.ID, "site registered in "+site.Region, application.Now())
	if err != nil {
		return model.Site{}, err
	}
	if err := application.Store.SaveEvent(event); err != nil {
		return model.Site{}, err
	}
	return site, nil
}

func (application *Application) FindSite(id string) (model.Site, error) {
	return application.Store.GetSite(strings.TrimSpace(id))
}

func (application *Application) ListAvailableSites(region string) []model.Site {
	requestedRegion := strings.TrimSpace(region)
	return catalog.AvailableSites(application.Store, requestedRegion)
}

func (application *Application) SitePickerRows(region string) []map[string]any {
	filter := model.SiteFilter{}.WithRegion(region)
	sites := catalog.SitePickerCandidates(application.Store, filter)
	rows := make([]map[string]any, 0, len(sites))
	for _, site := range sites {
		rows = append(rows, map[string]any{
			"id":           site.ID,
			"name":         site.Name,
			"region":       site.Region,
			"habitat":      site.Habitat,
			"availability": site.StateLabel(),
			"selectable":   site.IsSelectable(),
		})
	}
	return rows
}

func validateSiteInput(input CreateSiteInput) error {
	if len(strings.TrimSpace(input.Name)) < 3 {
		return catalog.ValidationError{Message: "name must contain at least 3 characters"}
	}
	if strings.TrimSpace(input.Region) == "" {
		return catalog.ValidationError{Message: "region is required"}
	}
	if strings.TrimSpace(input.Habitat) == "" {
		return catalog.ValidationError{Message: "habitat is required"}
	}
	for _, tag := range input.Tags {
		if strings.TrimSpace(tag) == "" {
			return catalog.ValidationError{Message: "tags must not contain an empty value"}
		}
	}
	return nil
}

func (application *Application) SitePickerSummary(region string) map[string]any {
	sites := application.ListAvailableSites(region)
	result := map[string]any{
		"region": strings.TrimSpace(region),
		"count":  len(sites),
		"sites":  sites,
	}
	return result
}

func (application *Application) HasAvailableSite(region string) bool {
	return len(application.ListAvailableSites(region)) > 0
}

func (application *Application) SitePickerReasons(region, habitat string) map[string]string {
	filter := model.SiteFilter{Region: region, Habitat: habitat}.Normalized()
	return catalog.SitePickerReasons(application.Store, filter)
}
