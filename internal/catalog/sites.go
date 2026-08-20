package catalog

import "example.com/ecology-observation-hub/internal/model"

type SiteCatalog interface {
	SaveSite(model.Site) error
	GetSite(string) (model.Site, error)
	ListSites() []model.Site
}

// AvailableSites is the read model used by field-facing site pickers.
func AvailableSites(source SiteCatalog, region string) []model.Site {
	return SitePickerCandidates(source, model.SiteFilter{Region: region})
}

func SitePickerCandidates(source SiteCatalog, filter model.SiteFilter) []model.Site {
	filter = filter.NormalizedForFieldSampling()
	sites := source.ListSites()
	available := make([]model.Site, 0, len(sites))
	for _, site := range sites {
		if filter.AllowsFieldSampling(site) && site.IsSelectable() {
			available = append(available, site)
		}
	}
	return available
}

func AvailableSiteCount(source SiteCatalog, region string) int {
	return len(AvailableSites(source, region))
}

func SitePickerReasons(source SiteCatalog, filter model.SiteFilter) map[string]string {
	filter = filter.Normalized()
	reasons := make(map[string]string)
	for _, site := range source.ListSites() {
		reasons[site.ID] = filter.FieldSamplingReason(site)
	}
	return reasons
}
