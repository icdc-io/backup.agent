package models

import (
	"time"
)

type Job struct {
	ID           uint      `json:"id"`
	AgentID      string    `json:"agent_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Action       string    `json:"action"`
	UUID         string    `json:"uuid"`
	JobID        uint      `json:"job_id"`
	StorageID    uint      `json:"storage_id"`
	InstanceID   string    `json:"instance_id"`
	InstanceName string    `json:"instance_name"`
	State        string    `json:"state"`
	Storage      Storage   `json:"storage"`
	Backup       Backup    `json:"backup"`
}

func (j *Job) SetBackup(backup Backup) {
	j.Backup = backup
}
