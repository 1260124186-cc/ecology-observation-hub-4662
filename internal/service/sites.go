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
	return catalog.AvailableSites(application.Store, strings.TrimSpace(region))
}

func (application *Application) PauseSite(id string) (model.Site, error) {
	site, err := application.FindSite(id)
	if err != nil {
		return model.Site{}, err
	}
	if err := site.Pause(application.Now()); err != nil {
		return model.Site{}, catalog.ValidationError{Message: err.Error()}
	}
	if err := application.Store.UpdateSite(site); err != nil {
		return model.Site{}, err
	}
	return site, nil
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
