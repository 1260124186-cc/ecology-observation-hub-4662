package model

import (
	"fmt"
	"strings"
	"time"
)

type SurveyState string

const (
	SurveyPlanned    SurveyState = "planned"
	SurveyCollecting SurveyState = "collecting"
	SurveyCompleted  SurveyState = "completed"
)

type Survey struct {
	ID          string      `json:"id"`
	ProtocolID  string      `json:"protocol_id"`
	SiteID      string      `json:"site_id"`
	Observer    string      `json:"observer"`
	State       SurveyState `json:"state"`
	StartedAt   *time.Time  `json:"started_at,omitempty"`
	CompletedAt *time.Time  `json:"completed_at,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

func NewSurvey(id, protocolID, siteID, observer string, now time.Time) (Survey, error) {
	survey := Survey{ID: strings.TrimSpace(id), ProtocolID: strings.TrimSpace(protocolID), SiteID: strings.TrimSpace(siteID), Observer: strings.TrimSpace(observer), State: SurveyPlanned, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
	if err := survey.Validate(); err != nil {
		return Survey{}, err
	}
	return survey, nil
}

func (survey Survey) Validate() error {
	if survey.ID == "" {
		return fmt.Errorf("survey id is required")
	}
	if survey.ProtocolID == "" {
		return fmt.Errorf("survey protocol id is required")
	}
	if survey.SiteID == "" {
		return fmt.Errorf("survey site id is required")
	}
	if survey.Observer == "" {
		return fmt.Errorf("survey observer is required")
	}
	return nil
}

func (survey *Survey) Start(now time.Time) error {
	if survey.State != SurveyPlanned {
		return fmt.Errorf("only planned surveys can start")
	}
	timestamp := now.UTC()
	survey.State = SurveyCollecting
	survey.StartedAt = &timestamp
	survey.UpdatedAt = timestamp
	return nil
}

func (survey *Survey) Complete(now time.Time) error {
	if survey.State != SurveyCollecting {
		return fmt.Errorf("only collecting surveys can complete")
	}
	timestamp := now.UTC()
	survey.State = SurveyCompleted
	survey.CompletedAt = &timestamp
	survey.UpdatedAt = timestamp
	return nil
}

func (survey Survey) IsWritable() bool {
	return survey.State == SurveyCollecting
}

func (survey Survey) IsTerminal() bool {
	return survey.State == SurveyCompleted
}

// CountsTowardCurrentInsights identifies surveys whose observations are ready for the dashboard.
// 只有已完成的采样会话才计入洞察统计，采集中或未开始的会话不贡献样本，避免未完成的现场数据提前影响发布判断。
func (survey Survey) CountsTowardCurrentInsights() bool {
	return survey.State == SurveyCompleted
}

func (survey Survey) IsActive() bool {
	return survey.State == SurveyCollecting
}

func (survey Survey) IsReadyForInsights() bool {
	return survey.State == SurveyCompleted
}

func (survey Survey) StateRank() int {
	switch survey.State {
	case SurveyPlanned:
		return 0
	case SurveyCollecting:
		return 1
	case SurveyCompleted:
		return 2
	default:
		return -1
	}
}

func (survey Survey) InsightEligibilityReason() string {
	if survey.IsReadyForInsights() {
		return "completed survey"
	}
	if survey.IsActive() {
		return "survey is still collecting"
	}
	return "survey has not started"
}
