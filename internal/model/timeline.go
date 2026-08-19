package model

import (
	"sort"
	"time"
)

type MetricPoint struct {
	Metric   string      `json:"metric"`
	Value    float64     `json:"value"`
	Unit     string      `json:"unit"`
	Captured time.Time   `json:"captured_at"`
	SurveyID string      `json:"survey_id"`
	Quality  QualityFlag `json:"quality"`
}

type MetricTimeline struct {
	Metric string        `json:"metric"`
	Points []MetricPoint `json:"points"`
}

func TimelineFor(metric string, observations []Observation) MetricTimeline {
	timeline := MetricTimeline{Metric: metric, Points: make([]MetricPoint, 0)}
	for _, observation := range observations {
		if observation.SameMetric(metric) {
			timeline.Points = append(timeline.Points, MetricPoint{Metric: observation.Metric, Value: observation.Value, Unit: observation.Unit, Captured: observation.Captured, SurveyID: observation.SurveyID, Quality: observation.Flag})
		}
	}
	sort.Slice(timeline.Points, func(left, right int) bool {
		return timeline.Points[left].Captured.Before(timeline.Points[right].Captured)
	})
	return timeline
}

func (timeline MetricTimeline) Count() int {
	return len(timeline.Points)
}

func (timeline MetricTimeline) First() (MetricPoint, bool) {
	if len(timeline.Points) == 0 {
		return MetricPoint{}, false
	}
	return timeline.Points[0], true
}

func (timeline MetricTimeline) Last() (MetricPoint, bool) {
	if len(timeline.Points) == 0 {
		return MetricPoint{}, false
	}
	return timeline.Points[len(timeline.Points)-1], true
}

func (timeline MetricTimeline) Minimum() (MetricPoint, bool) {
	if len(timeline.Points) == 0 {
		return MetricPoint{}, false
	}
	minimum := timeline.Points[0]
	for _, point := range timeline.Points[1:] {
		if point.Value < minimum.Value {
			minimum = point
		}
	}
	return minimum, true
}

func (timeline MetricTimeline) Maximum() (MetricPoint, bool) {
	if len(timeline.Points) == 0 {
		return MetricPoint{}, false
	}
	maximum := timeline.Points[0]
	for _, point := range timeline.Points[1:] {
		if point.Value > maximum.Value {
			maximum = point
		}
	}
	return maximum, true
}

func (timeline MetricTimeline) Average() (float64, bool) {
	if len(timeline.Points) == 0 {
		return 0, false
	}
	total := 0.0
	for _, point := range timeline.Points {
		total += point.Value
	}
	return total / float64(len(timeline.Points)), true
}

func (timeline MetricTimeline) Delta() (float64, bool) {
	first, firstExists := timeline.First()
	last, lastExists := timeline.Last()
	if !firstExists || !lastExists || first.Captured.Equal(last.Captured) {
		return 0, false
	}
	return last.Value - first.Value, true
}

func (timeline MetricTimeline) Units() []string {
	unique := make(map[string]struct{})
	for _, point := range timeline.Points {
		unique[point.Unit] = struct{}{}
	}
	units := make([]string, 0, len(unique))
	for unit := range unique {
		units = append(units, unit)
	}
	sort.Strings(units)
	return units
}

func (timeline MetricTimeline) ReviewCount() int {
	count := 0
	for _, point := range timeline.Points {
		if point.Quality == QualityReview {
			count++
		}
	}
	return count
}
