package model

import (
	"fmt"
	"math"
	"strings"
)

type MetricRule struct {
	Metric  string  `json:"metric"`
	Unit    string  `json:"unit"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
}

func NewMetricRule(metric, unit string, minimum, maximum float64) (MetricRule, error) {
	rule := MetricRule{Metric: strings.ToLower(strings.TrimSpace(metric)), Unit: strings.TrimSpace(unit), Minimum: minimum, Maximum: maximum}
	if err := rule.Validate(); err != nil {
		return MetricRule{}, err
	}
	return rule, nil
}

func (rule MetricRule) Validate() error {
	if rule.Metric == "" {
		return fmt.Errorf("metric rule metric is required")
	}
	if rule.Unit == "" {
		return fmt.Errorf("metric rule unit is required")
	}
	if math.IsNaN(rule.Minimum) || math.IsNaN(rule.Maximum) || math.IsInf(rule.Minimum, 0) || math.IsInf(rule.Maximum, 0) {
		return fmt.Errorf("metric rule bounds must be finite")
	}
	if rule.Minimum < 0 {
		return fmt.Errorf("metric rule minimum must be non-negative")
	}
	if rule.Maximum <= rule.Minimum {
		return fmt.Errorf("metric rule maximum must exceed minimum")
	}
	return nil
}

func (rule MetricRule) Contains(value float64) bool {
	return value >= rule.Minimum && value <= rule.Maximum
}

func (rule MetricRule) Span() float64 {
	return rule.Maximum - rule.Minimum
}

func (rule MetricRule) Normalized(value float64) float64 {
	if rule.Span() == 0 {
		return 0
	}
	return (value - rule.Minimum) / rule.Span()
}

type RuleSet struct {
	ProtocolID string       `json:"protocol_id"`
	Rules      []MetricRule `json:"rules"`
}

func (set RuleSet) ValidateFor(protocol Protocol) error {
	if set.ProtocolID != protocol.ID {
		return fmt.Errorf("rule set belongs to a different protocol")
	}
	if len(set.Rules) != len(protocol.Metrics) {
		return fmt.Errorf("rule set must describe every protocol metric")
	}
	seen := make(map[string]struct{}, len(set.Rules))
	for _, rule := range set.Rules {
		if err := rule.Validate(); err != nil {
			return err
		}
		if !protocol.Requires(rule.Metric) {
			return fmt.Errorf("rule uses metric %q that protocol does not require", rule.Metric)
		}
		if _, exists := seen[rule.Metric]; exists {
			return fmt.Errorf("rule set repeats metric %q", rule.Metric)
		}
		seen[rule.Metric] = struct{}{}
	}
	return nil
}

// Evaluate 按协议规则评估读数质量：数值落在允许区间内为已接受，越界则需人工复核
func (set RuleSet) Evaluate(observation Observation) QualityFlag {
	for _, rule := range set.Rules {
		if rule.Metric == observation.Metric {
			if rule.Contains(observation.Value) {
				return QualityAccepted
			}
			return QualityReview
		}
	}
	return QualityAccepted
}

func (set RuleSet) Metrics() []string {
	result := make([]string, 0, len(set.Rules))
	for _, rule := range set.Rules {
		result = append(result, rule.Metric)
	}
	return result
}
