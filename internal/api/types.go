package api

type SubmitJobRequest struct {
	Model    string `json:"model"`
	Prompt   string `json:"prompt"`
	Priority string `json:"priority"`
}

type SubmitJobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

type JobStatusResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
	Result string `json:"result,omitempty"`
}
