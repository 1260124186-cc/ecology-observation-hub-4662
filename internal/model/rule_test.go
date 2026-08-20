package model_test

import (
	"testing"

	"example.com/ecology-observation-hub/internal/model"
)

func TestRuleSetEvaluateMarksOutOfRangeReadingsForReview(t *testing.T) {
	rules := model.RuleSet{ProtocolID: "protocol-forest", Rules: []model.MetricRule{
		{Metric: "canopy_cover", Unit: "percent", Minimum: 0, Maximum: 100},
		{Metric: "plant_count", Unit: "count", Minimum: 0, Maximum: 5000},
	}}
	// 超出协议上限的树冠覆盖率应停留在待人工复核
	outOfRange := model.Observation{Metric: "canopy_cover", Value: 140}
	if flag := rules.Evaluate(outOfRange); flag != model.QualityReview {
		t.Fatalf("expected out-of-range reading to require review, got %q", flag)
	}
	// 落在区间内的读数按已接受处理
	for _, value := range []float64{0, 55, 100} {
		inRange := model.Observation{Metric: "canopy_cover", Value: value}
		if flag := rules.Evaluate(inRange); flag != model.QualityAccepted {
			t.Fatalf("expected reading %v to be accepted, got %q", value, flag)
		}
	}
}
