package model

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type ProtocolState string

const (
	ProtocolDraft   ProtocolState = "draft"
	ProtocolActive  ProtocolState = "active"
	ProtocolRetired ProtocolState = "retired"
)

type Protocol struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Theme     string        `json:"theme"`
	Metrics   []string      `json:"metrics"`
	State     ProtocolState `json:"state"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

func NewProtocol(id, name, theme string, metrics []string, now time.Time) (Protocol, error) {
	protocol := Protocol{ID: strings.TrimSpace(id), Name: strings.TrimSpace(name), Theme: strings.TrimSpace(theme), Metrics: normalizeMetrics(metrics), State: ProtocolDraft, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
	if err := protocol.Validate(); err != nil {
		return Protocol{}, err
	}
	return protocol, nil
}

func (protocol Protocol) Validate() error {
	if protocol.ID == "" {
		return fmt.Errorf("protocol id is required")
	}
	if len(protocol.Name) < 3 {
		return fmt.Errorf("protocol name must contain at least 3 characters")
	}
	if protocol.Theme == "" {
		return fmt.Errorf("protocol theme is required")
	}
	if len(protocol.Metrics) == 0 {
		return fmt.Errorf("protocol needs at least one metric")
	}
	for _, metric := range protocol.Metrics {
		if metric == "" {
			return fmt.Errorf("protocol metric must not be empty")
		}
	}
	return nil
}

func (protocol *Protocol) Activate(now time.Time) error {
	if protocol.State != ProtocolDraft {
		return fmt.Errorf("only draft protocols can become active")
	}
	if len(protocol.Metrics) == 0 {
		return fmt.Errorf("protocol without metrics cannot become active")
	}
	protocol.State = ProtocolActive
	protocol.UpdatedAt = now.UTC()
	return nil
}

// Requires 判断指标是否属于协议事先声明的观测项。
// 采用大小写敏感的精确匹配，仅清理首尾空白；名称相近（如仅大小写不同）的读数不算声明项，应被拒绝。
func (protocol Protocol) Requires(metric string) bool {
	needle := strings.TrimSpace(metric)
	if needle == "" || protocol.State == ProtocolRetired {
		return false
	}
	for _, candidate := range protocol.Metrics {
		if needle == candidate {
			return true
		}
	}
	return false
}

func (protocol Protocol) MissingMetrics(observed []string) []string {
	present := make(map[string]struct{}, len(observed))
	for _, metric := range observed {
		present[strings.ToLower(strings.TrimSpace(metric))] = struct{}{}
	}
	missing := make([]string, 0)
	for _, metric := range protocol.Metrics {
		if _, exists := present[metric]; !exists {
			missing = append(missing, metric)
		}
	}
	sort.Strings(missing)
	return missing
}

func normalizeMetrics(metrics []string) []string {
	unique := make(map[string]struct{}, len(metrics))
	for _, metric := range metrics {
		value := strings.ToLower(strings.TrimSpace(metric))
		if value != "" {
			unique[value] = struct{}{}
		}
	}
	values := make([]string, 0, len(unique))
	for value := range unique {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}
