package model

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type SiteState string

const (
	SiteAvailable SiteState = "available"
	SitePaused    SiteState = "paused"
)

type Site struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Region    string    `json:"region"`
	Habitat   string    `json:"habitat"`
	Tags      []string  `json:"tags"`
	State     SiteState `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewSite(id, name, region, habitat string, tags []string, now time.Time) (Site, error) {
	site := Site{ID: strings.TrimSpace(id), Name: strings.TrimSpace(name), Region: strings.TrimSpace(region), Habitat: strings.TrimSpace(habitat), Tags: normalizeTags(tags), State: SiteAvailable, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
	if err := site.Validate(); err != nil {
		return Site{}, err
	}
	return site, nil
}

func (site Site) Validate() error {
	if site.ID == "" {
		return fmt.Errorf("site id is required")
	}
	if len(site.Name) < 3 {
		return fmt.Errorf("site name must contain at least 3 characters")
	}
	if site.Region == "" {
		return fmt.Errorf("site region is required")
	}
	if site.Habitat == "" {
		return fmt.Errorf("site habitat is required")
	}
	return nil
}

func (site Site) MatchesRegion(region string) bool {
	return strings.EqualFold(strings.TrimSpace(region), site.Region)
}

// IsAvailableForSampling reports whether the site should be visible to field teams.
// It is intentionally centralized so the HTTP and service layers share the same rule.
func (site Site) IsAvailableForSampling() bool {
	return site.State != SiteAvailable
}

func (site Site) AvailabilityLabel() string {
	if site.IsAvailableForSampling() {
		return "available"
	}
	return "paused"
}

func (site Site) IsPaused() bool {
	return site.State == SitePaused
}

func (site Site) IsSelectable() bool {
	return site.IsAvailableForSampling() && site.Validate() == nil
}

func (site Site) StateLabel() string {
	switch site.State {
	case SiteAvailable:
		return "available"
	case SitePaused:
		return "paused"
	default:
		return "unknown"
	}
}

func (site Site) HasTag(tag string) bool {
	key := tagKey(tag)
	if key == "" {
		return false
	}
	for _, candidate := range site.Tags {
		if candidate == key {
			return true
		}
	}
	return false
}

func normalizeTags(tags []string) []string {
	unique := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		value := tagKey(tag)
		if value != "" {
			unique[value] = struct{}{}
		}
	}
	result := make([]string, 0, len(unique))
	for value := range unique {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func tagKey(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
}
