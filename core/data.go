package core

type RunStatus string

const (
	RunStatusRunning    RunStatus = "Running"
	RunStatusSkipped    RunStatus = "Skipped"
	RunStatusSucceeded  RunStatus = "Succeeded"
	RunStatusFailed     RunStatus = "Failed"
	RunStatusTerminated RunStatus = "Terminated"
)

type RunShow struct {
	ID              int64  `json:"id"`
	JobName         string `json:"job_name"`
	StartTime       string `json:"start_time"`
	EndTime         string `json:"end_time"`
	LogFile         string `json:"log_file"`
	SystemLogFile   string `json:"system_log_file"`
	Status          string `json:"status"`
	Duration        string `json:"duration"`
	DurationSeconds string `json:"duration_seconds"`
	Pid             string `json:"pid"`
	IsArchived      bool   `json:"is_archived"`
}

type RunNotify struct {
	Run          RunShow      `json:"run"`
	Job          JobShow      `json:"job"`
	StatusConfig StatusConfig `json:"status_config"`
	Hostname     string       `json:"hostname"`
}

type JobShow struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	NotifyLogContent bool   `json:"notify_log_content"`
}

type StatusConfig struct {
	Succeeded  bool `json:"succeeded"`
	Failed     bool `json:"failed"`
	Running    bool `json:"running"`
	Skipped    bool `json:"skipped"`
	Terminated bool `json:"terminated"`
}
