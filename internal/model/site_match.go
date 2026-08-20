package model

import "strings"

type SiteFilter struct {
	Region       string    `json:"region,omitempty"`
	Habitat      string    `json:"habitat,omitempty"`
	RequiredTags []string  `json:"required_tags,omitempty"`
	State        SiteState `json:"state,omitempty"`
}

func (filter SiteFilter) AllowsFieldSampling(site Site) bool {
	if !site.IsAvailableForSampling() {
		return false
	}
	return filter.Matches(site)
}

func (filter SiteFilter) Matches(site Site) bool {
	if filter.Region != "" && !strings.EqualFold(strings.TrimSpace(filter.Region), site.Region) {
		return false
	}
	if filter.Habitat != "" && !strings.EqualFold(strings.TrimSpace(filter.Habitat), site.Habitat) {
		return false
	}
	if filter.State != "" && filter.State != site.State {
		return false
	}
	for _, tag := range filter.RequiredTags {
		if !containsTag(site.Tags, tag) {
			return false
		}
	}
	return true
}

func (filter SiteFilter) Normalized() SiteFilter {
	result := SiteFilter{Region: strings.TrimSpace(filter.Region), Habitat: strings.TrimSpace(filter.Habitat), State: filter.State, RequiredTags: make([]string, 0, len(filter.RequiredTags))}
	for _, tag := range filter.RequiredTags {
		if value := strings.ToLower(strings.TrimSpace(tag)); value != "" {
			result.RequiredTags = append(result.RequiredTags, value)
		}
	}
	return result
}

func containsTag(tags []string, wanted string) bool {
	needle := strings.ToLower(strings.TrimSpace(wanted))
	for _, tag := range tags {
		if tag == needle {
			return true
		}
	}
	return false
}

func (filter SiteFilter) HasConstraints() bool {
	return strings.TrimSpace(filter.Region) != "" || strings.TrimSpace(filter.Habitat) != "" || len(filter.RequiredTags) > 0 || filter.State != ""
}

func (filter SiteFilter) WithRegion(region string) SiteFilter {
	filter.Region = strings.TrimSpace(region)
	return filter.Normalized()
}

func (filter SiteFilter) NormalizedForFieldSampling() SiteFilter {
	result := filter.Normalized()
	if result.State == "" {
		result.State = SiteAvailable
	}
	return result
}

func (filter SiteFilter) FieldSamplingReason(site Site) string {
	if !site.IsAvailableForSampling() {
		return "site is paused"
	}
	if filter.Region != "" && !site.MatchesRegion(filter.Region) {
		return "site is outside requested region"
	}
	if filter.Habitat != "" && !strings.EqualFold(strings.TrimSpace(filter.Habitat), site.Habitat) {
		return "site habitat does not match"
	}
	return "eligible"
}
