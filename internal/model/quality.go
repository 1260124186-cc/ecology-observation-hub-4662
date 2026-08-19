package model

import "sort"

type QualitySummary struct {
	SurveyID       string   `json:"survey_id"`
	Expected       int      `json:"expected_metrics"`
	Captured       int      `json:"captured_metrics"`
	Missing        []string `json:"missing_metrics"`
	ReviewRequired int      `json:"review_required"`
	Ready          bool     `json:"ready"`
}

func BuildQualitySummary(protocol Protocol, survey Survey, observations []Observation) QualitySummary {
	metrics := make([]string, 0, len(observations))
	reviewRequired := 0
	for _, observation := range observations {
		metrics = append(metrics, observation.Metric)
		if observation.NeedsReview() {
			reviewRequired++
		}
	}
	missing := protocol.MissingMetrics(metrics)
	sort.Strings(metrics)
	return QualitySummary{SurveyID: survey.ID, Expected: len(protocol.Metrics), Captured: len(metrics), Missing: missing, ReviewRequired: reviewRequired, Ready: len(missing) == 0}
}

func (summary QualitySummary) Complete() bool {
	return summary.Ready && summary.ReviewRequired == 0
}

func (summary QualitySummary) HasMissingMetric(metric string) bool {
	for _, missing := range summary.Missing {
		if missing == metric {
			return true
		}
	}
	return false
}
