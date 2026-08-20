package model

import (
	"sort"
)

type MetricStatistics struct {
	Metric      string  `json:"metric"`
	Count       int     `json:"count"`
	Minimum     float64 `json:"minimum"`
	Maximum     float64 `json:"maximum"`
	Average     float64 `json:"average"`
	Latest      float64 `json:"latest"`
	ReviewCount int     `json:"review_count"`
	Unit        string  `json:"unit"`
}

func StatisticsFor(metric string, observations []Observation) (MetricStatistics, bool) {
	matching := TimelineFor(metric, observations)
	if matching.Count() == 0 {
		return MetricStatistics{}, false
	}
	minimum, _ := matching.Minimum()
	maximum, _ := matching.Maximum()
	average, _ := matching.Average()
	latest, _ := matching.Last()
	units := matching.Units()
	unit := "mixed"
	if len(units) == 1 {
		unit = units[0]
	}
	return MetricStatistics{Metric: matching.Metric, Count: matching.Count(), Minimum: minimum.Value, Maximum: maximum.Value, Average: average, Latest: latest.Value, ReviewCount: matching.ReviewCount(), Unit: unit}, true
}

type ProtocolStatistics struct {
	ProtocolID string             `json:"protocol_id"`
	Metrics    []MetricStatistics `json:"metrics"`
}

func BuildProtocolStatistics(protocol Protocol, observations []Observation) ProtocolStatistics {
	statistics := ProtocolStatistics{ProtocolID: protocol.ID, Metrics: make([]MetricStatistics, 0, len(protocol.Metrics))}
	for _, metric := range protocol.Metrics {
		if item, exists := StatisticsFor(metric, observations); exists {
			statistics.Metrics = append(statistics.Metrics, item)
		} else {
			statistics.Metrics = append(statistics.Metrics, MetricStatistics{Metric: metric})
		}
	}
	sort.Slice(statistics.Metrics, func(left, right int) bool { return statistics.Metrics[left].Metric < statistics.Metrics[right].Metric })
	return statistics
}

func (statistics ProtocolStatistics) TotalSamples() int {
	total := 0
	for _, item := range statistics.Metrics {
		total += item.Count
	}
	return total
}

func (statistics ProtocolStatistics) ReviewSamples() int {
	total := 0
	for _, item := range statistics.Metrics {
		total += item.ReviewCount
	}
	return total
}

func (statistics ProtocolStatistics) CompleteMetrics() int {
	count := 0
	for _, item := range statistics.Metrics {
		if item.Count > 0 {
			count++
		}
	}
	return count
}

func (statistics ProtocolStatistics) EmptyMetrics() []string {
	missing := make([]string, 0)
	for _, item := range statistics.Metrics {
		if item.Count == 0 {
			missing = append(missing, item.Metric)
		}
	}
	return missing
}

func (statistics ProtocolStatistics) HasMixedUnits() bool {
	for _, item := range statistics.Metrics {
		if item.Unit == "mixed" {
			return true
		}
	}
	return false
}

func (statistics ProtocolStatistics) HasSamples() bool {
	return statistics.TotalSamples() > 0
}

func BuildCurrentProtocolStatistics(protocol Protocol, observations []Observation) ProtocolStatistics {
	return BuildProtocolStatistics(protocol, observations)
}

func (statistics ProtocolStatistics) SummaryLabel() string {
	if statistics.TotalSamples() == 0 {
		return "no completed samples"
	}
	return "completed samples available"
}

func (statistics ProtocolStatistics) MetricNames() []string {
	names := make([]string, 0, len(statistics.Metrics))
	for _, item := range statistics.Metrics {
		names = append(names, item.Metric)
	}
	sort.Strings(names)
	return names
}

func (statistics ProtocolStatistics) MetricsWithSamples() []MetricStatistics {
	result := make([]MetricStatistics, 0)
	for _, item := range statistics.Metrics {
		if item.Count > 0 {
			result = append(result, item)
		}
	}
	return result
}

func (statistics ProtocolStatistics) HasReviewSamples() bool {
	return statistics.ReviewSamples() > 0
}
