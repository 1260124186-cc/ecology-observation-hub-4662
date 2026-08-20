package catalog

import "example.com/ecology-observation-hub/internal/model"

type ProtocolCatalog interface {
	SaveProtocol(model.Protocol) error
	GetProtocol(string) (model.Protocol, error)
	ListProtocols() []model.Protocol
}

func ActiveProtocols(source ProtocolCatalog) []model.Protocol {
	protocols := source.ListProtocols()
	active := make([]model.Protocol, 0, len(protocols))
	for _, protocol := range protocols {
		if protocol.State == model.ProtocolActive {
			active = append(active, protocol)
		}
	}
	return active
}

func EvaluateObservationRule(rules model.RuleSet, observation model.Observation) model.QualityFlag {
	return rules.Evaluate(observation)
}
