package models

import (
	"time"
)

type Agent struct {
	ID        string    `json:"id"`
	Hostname  string    `json:"hostname"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	LastSeen  time.Time `json:"last_seen"`
}

func NewAgent(id, hostname string) *Agent {
	now := time.Now()
	return &Agent{
		ID:        id,
		Hostname:  hostname,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
		LastSeen:  now,
	}
}

func (a *Agent) IsActive(timeout time.Duration) bool {
	return a.Status == "active" && time.Since(a.LastSeen) < timeout
}

func (a *Agent) UpdateLastSeen() {
	a.LastSeen = time.Now()
	a.UpdatedAt = a.LastSeen
}

func (a *Agent) SetStatus(status string) {
	a.Status = status
	a.UpdatedAt = time.Now()
}
