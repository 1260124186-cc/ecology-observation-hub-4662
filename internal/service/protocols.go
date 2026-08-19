package service

import (
	"strings"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/model"
)

type CreateProtocolInput struct {
	Name    string   `json:"name"`
	Theme   string   `json:"theme"`
	Metrics []string `json:"metrics"`
}

func (application *Application) CreateProtocol(input CreateProtocolInput) (model.Protocol, error) {
	if err := validateProtocolInput(input); err != nil {
		return model.Protocol{}, err
	}
	protocol, err := model.NewProtocol(application.ProtocolID(), input.Name, input.Theme, input.Metrics, application.Now())
	if err != nil {
		return model.Protocol{}, catalog.ValidationError{Message: err.Error()}
	}
	if err := protocol.Activate(application.Now()); err != nil {
		return model.Protocol{}, err
	}
	if err := application.Store.SaveProtocol(protocol); err != nil {
		return model.Protocol{}, err
	}
	event, err := model.NewEvent(application.EventID(), model.EventProtocolPublished, protocol.ID, "protocol published for "+protocol.Theme, application.Now())
	if err != nil {
		return model.Protocol{}, err
	}
	if err := application.Store.SaveEvent(event); err != nil {
		return model.Protocol{}, err
	}
	return protocol, nil
}

func (application *Application) FindProtocol(id string) (model.Protocol, error) {
	protocol, err := application.Store.GetProtocol(strings.TrimSpace(id))
	if err != nil {
		return model.Protocol{}, err
	}
	return protocol, nil
}

func (application *Application) ListActiveProtocols() []model.Protocol {
	return catalog.ActiveProtocols(application.Store)
}

func validateProtocolInput(input CreateProtocolInput) error {
	if len(strings.TrimSpace(input.Name)) < 3 {
		return catalog.ValidationError{Message: "name must contain at least 3 characters"}
	}
	if strings.TrimSpace(input.Theme) == "" {
		return catalog.ValidationError{Message: "theme is required"}
	}
	if len(input.Metrics) == 0 {
		return catalog.ValidationError{Message: "at least one metric is required"}
	}
	seen := make(map[string]struct{}, len(input.Metrics))
	for _, metric := range input.Metrics {
		value := strings.ToLower(strings.TrimSpace(metric))
		if value == "" {
			return catalog.ValidationError{Message: "metrics must not contain an empty value"}
		}
		if _, exists := seen[value]; exists {
			return catalog.ValidationError{Message: "metrics must be unique"}
		}
		seen[value] = struct{}{}
	}
	return nil
}
