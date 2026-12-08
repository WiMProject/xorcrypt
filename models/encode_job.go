package models

import "time"

// Encode job status values.
const (
	JobDone   = "done"
	JobFailed = "failed"
)

// EncodeJob is one protected payload produced through the engine.
type EncodeJob struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Profile   string    `json:"profile" db:",default"`
	Status    string    `json:"status" db:",default"`
	Error     *string   `json:"error"`
	BytesIn   int64     `json:"bytes_in" db:",default"`
	BytesOut  int64     `json:"bytes_out" db:",default"`
	Stats     *string   `json:"stats"`
	Output    *string   `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
