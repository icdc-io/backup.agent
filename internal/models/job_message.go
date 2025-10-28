package models

import "time"

type JobMessage struct {
	UUID         string    `json:"uuid"`
	JobID        uint      `json:"job_id"`
	Action       string    `json:"action"`
	AgentID      string    `json:"agent_id"`
	InstanceID   string    `json:"instance_id"`
	InstanceName string    `json:"instance_name"`
	State        string    `json:"state"`
	Storage      Storage   `json:"storage"`
	Backup       Backup    `json:"backup"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
