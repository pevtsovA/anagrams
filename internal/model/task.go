package model

type TaskStatus string

const (
	StatusCompleted TaskStatus = "completed"
	StatusPending   TaskStatus = "pending"
	StatusFailed    TaskStatus = "failed"
)

type AnagramsRequest struct {
	Words         []string `json:"words"`
	CaseSensitive bool     `json:"case_sensitive"`
}

type AnagramTask struct {
	TaskID           string     `json:"task_id"`
	Status           TaskStatus `json:"status"`
	Result           [][]string `json:"result,omitempty"`
	ProcessingTimeMs int64      `json:"processing_time_ms,omitempty"`
	GroupsCount      int        `json:"groups_count,omitempty"`
	Words            []string   `json:"-"`
	CaseSensitive    bool       `json:"-"`
}
