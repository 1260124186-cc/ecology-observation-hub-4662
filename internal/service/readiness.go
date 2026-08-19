package service

import (
	"sort"
	"strings"
	"time"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type SiteReadiness struct {
	SiteID            string     `json:"site_id"`
	SiteName          string     `json:"site_name"`
	Region            string     `json:"region"`
	Habitat           string     `json:"habitat"`
	Available         bool       `json:"available"`
	CompletedSurveys  int        `json:"completed_surveys"`
	CollectingSurveys int        `json:"collecting_surveys"`
	CapturedMetrics   int        `json:"captured_metrics"`
	RequiredMetrics   int        `json:"required_metrics"`
	MissingMetrics    []string   `json:"missing_metrics"`
	ReviewRequired    int        `json:"review_required"`
	LatestCapture     *time.Time `json:"latest_capture_at,omitempty"`
	ReadinessScore    int        `json:"readiness_score"`
	ReadinessStatus   string     `json:"readiness_status"`
}

type ProtocolReadiness struct {
	ProtocolID      string          `json:"protocol_id"`
	ProtocolName    string          `json:"protocol_name"`
	EvaluatedAt     time.Time       `json:"evaluated_at"`
	RequiredMetrics []string        `json:"required_metrics"`
	Sites           []SiteReadiness `json:"sites"`
	ReadySiteCount  int             `json:"ready_site_count"`
	PausedSiteCount int             `json:"paused_site_count"`
}

func (application *Application) Readiness(protocolID string, region string) (ProtocolReadiness, error) {
	protocol, err := application.FindProtocol(strings.TrimSpace(protocolID))
	if err != nil {
		return ProtocolReadiness{}, err
	}
	readiness := ProtocolReadiness{
		ProtocolID:      protocol.ID,
		ProtocolName:    protocol.Name,
		EvaluatedAt:     application.Now(),
		RequiredMetrics: append([]string(nil), protocol.Metrics...),
		Sites:           make([]SiteReadiness, 0),
	}
	for _, site := range application.Store.ListSites() {
		if region != "" && !site.MatchesRegion(region) {
			continue
		}
		item := application.evaluateSiteReadiness(protocol, site)
		if item.ReadinessStatus == "ready" {
			readiness.ReadySiteCount++
		}
		if !item.Available {
			readiness.PausedSiteCount++
		}
		readiness.Sites = append(readiness.Sites, item)
	}
	sort.Slice(readiness.Sites, func(left, right int) bool {
		if readiness.Sites[left].ReadinessScore == readiness.Sites[right].ReadinessScore {
			return readiness.Sites[left].SiteName < readiness.Sites[right].SiteName
		}
		return readiness.Sites[left].ReadinessScore > readiness.Sites[right].ReadinessScore
	})
	return readiness, nil
}

func (application *Application) evaluateSiteReadiness(protocol model.Protocol, site model.Site) SiteReadiness {
	item := SiteReadiness{
		SiteID:          site.ID,
		SiteName:        site.Name,
		Region:          site.Region,
		Habitat:         site.Habitat,
		Available:       site.State == model.SiteAvailable,
		RequiredMetrics: len(protocol.Metrics),
		MissingMetrics:  append([]string(nil), protocol.Metrics...),
	}
	metricSeen := make(map[string]struct{}, len(protocol.Metrics))
	latest := time.Time{}
	for _, survey := range application.Store.ListSurveys(protocol.ID) {
		if survey.SiteID != site.ID {
			continue
		}
		switch survey.State {
		case model.SurveyCompleted:
			item.CompletedSurveys++
		case model.SurveyCollecting:
			item.CollectingSurveys++
		}
		for _, observation := range application.Store.ListObservations(survey.ID) {
			metricSeen[observation.Metric] = struct{}{}
			if observation.NeedsReview() {
				item.ReviewRequired++
			}
			if latest.IsZero() || observation.Captured.After(latest) {
				latest = observation.Captured
			}
		}
	}
	for _, metric := range protocol.Metrics {
		if _, exists := metricSeen[metric]; exists {
			item.CapturedMetrics++
		}
	}
	item.MissingMetrics = missingFromSeen(protocol.Metrics, metricSeen)
	if !latest.IsZero() {
		timestamp := latest
		item.LatestCapture = &timestamp
	}
	item.ReadinessScore = readinessScore(item)
	item.ReadinessStatus = readinessStatus(item)
	return item
}

func missingFromSeen(required []string, seen map[string]struct{}) []string {
	missing := make([]string, 0)
	for _, metric := range required {
		if _, exists := seen[metric]; !exists {
			missing = append(missing, metric)
		}
	}
	sort.Strings(missing)
	return missing
}

func readinessScore(item SiteReadiness) int {
	if !item.Available {
		return 0
	}
	score := 20
	if item.RequiredMetrics > 0 {
		score += (item.CapturedMetrics * 60) / item.RequiredMetrics
	}
	if item.CompletedSurveys > 0 {
		score += 20
	}
	if item.CollectingSurveys > 0 {
		score += 5
	}
	if item.ReviewRequired > 0 {
		score -= min(20, item.ReviewRequired*5)
	}
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

func readinessStatus(item SiteReadiness) string {
	if !item.Available {
		return "paused"
	}
	if item.RequiredMetrics == 0 {
		return "unconfigured"
	}
	if item.ReviewRequired > 0 {
		return "review"
	}
	if item.CapturedMetrics == item.RequiredMetrics && item.CompletedSurveys > 0 {
		return "ready"
	}
	if item.CapturedMetrics > 0 || item.CollectingSurveys > 0 {
		return "in_progress"
	}
	return "awaiting_sampling"
}

func min(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func (application *Application) ReadinessEvents(protocolID string) ([]model.Event, error) {
	if _, err := application.FindProtocol(protocolID); err != nil {
		return nil, err
	}
	events := catalog.EventsOfKind(application.Store, "", model.EventSurveyCompleted)
	result := make([]model.Event, 0, len(events))
	for _, event := range events {
		survey, err := application.Store.GetSurvey(event.SubjectID)
		if err == nil && survey.ProtocolID == protocolID {
			result = append(result, event)
		}
	}
	return result, nil
}
