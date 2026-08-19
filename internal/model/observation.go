package model

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type QualityFlag string

const (
	QualityAccepted QualityFlag = "accepted"
	QualityReview   QualityFlag = "review"
)

type Observation struct {
	ID        string      `json:"id"`
	SurveyID  string      `json:"survey_id"`
	Metric    string      `json:"metric"`
	Value     float64     `json:"value"`
	Unit      string      `json:"unit"`
	Flag      QualityFlag `json:"flag"`
	Captured  time.Time   `json:"captured_at"`
	CreatedAt time.Time   `json:"created_at"`
}

func NewObservation(id, surveyID, metric string, value float64, unit string, captured time.Time, now time.Time) (Observation, error) {
	observation := Observation{ID: strings.TrimSpace(id), SurveyID: strings.TrimSpace(surveyID), Metric: strings.ToLower(strings.TrimSpace(metric)), Value: value, Unit: strings.TrimSpace(unit), Flag: assessQuality(value), Captured: captured.UTC(), CreatedAt: now.UTC()}
	if err := observation.Validate(); err != nil {
		return Observation{}, err
	}
	return observation, nil
}

func (observation Observation) Validate() error {
	if observation.ID == "" {
		return fmt.Errorf("observation id is required")
	}
	if observation.SurveyID == "" {
		return fmt.Errorf("observation survey id is required")
	}
	if observation.Metric == "" {
		return fmt.Errorf("observation metric is required")
	}
	if observation.Unit == "" {
		return fmt.Errorf("observation unit is required")
	}
	if math.IsNaN(observation.Value) || math.IsInf(observation.Value, 0) || observation.Value < 0 {
		return fmt.Errorf("observation value must be a finite non-negative number")
	}
	if observation.Captured.IsZero() {
		return fmt.Errorf("observation captured time is required")
	}
	return nil
}

func (observation Observation) NeedsReview() bool {
	return observation.Flag == QualityReview
}

func (observation Observation) SameMetric(metric string) bool {
	return observation.Metric == strings.ToLower(strings.TrimSpace(metric))
}

func assessQuality(value float64) QualityFlag {
	if value > 10000 {
		return QualityReview
	}
	return QualityAccepted
}
