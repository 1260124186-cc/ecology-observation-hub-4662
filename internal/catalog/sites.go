package catalog

import "example.com/ecology-observation-hub/internal/model"

type SiteCatalog interface {
	SaveSite(model.Site) error
	GetSite(string) (model.Site, error)
	ListSites() []model.Site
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
