package model

import "time"

type (
	// Response captures the outcome of a sent request for display in the TUI and
	// for the history log.
	Response struct {
		Status     string        `json:"status"`
		StatusCode int           `json:"statusCode"`
		Proto      string        `json:"proto"`
		Headers    []KeyValue    `json:"headers"`
		Body       string        `json:"body"`
		Duration   time.Duration `json:"duration"`
		Size       int64         `json:"size"`
	}

	// HistoryEntry records a sent request and a short summary of its response.
	HistoryEntry struct {
		When       time.Time     `json:"when"`
		Method     string        `json:"method"`
		URL        string        `json:"url"`
		StatusCode int           `json:"statusCode"`
		Duration   time.Duration `json:"duration"`
		Request    *Request      `json:"request"`
	}
)
