package catalog

import "example.com/ecology-observation-hub/internal/model"

type SiteCatalog interface {
	SaveSite(model.Site) error
	GetSite(string) (model.Site, error)
	UpdateSite(model.Site) error
	ListSites() []model.Site
}

func CanCollectAtSite(source SiteCatalog, siteID string) error {
	site, err := source.GetSite(siteID)
	if err != nil {
		return err
	}
	if !site.IsAvailable() {
		return ValidationError{Message: "site is not available"}
	}
	return nil
}

func AvailableSites(source SiteCatalog, region string) []model.Site {
	sites := source.ListSites()
	available := make([]model.Site, 0, len(sites))
	for _, site := range sites {
		if site.State == model.SiteAvailable && (region == "" || site.MatchesRegion(region)) {
			available = append(available, site)
		}
	}
	return available
}
