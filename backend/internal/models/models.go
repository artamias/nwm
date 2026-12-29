// Package models holds the data types shared by the services and the API.
package models

import "time"

type DomainRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type IP struct {
	ID          int64       `json:"id"`
	Address     string      `json:"address"`
	Description string      `json:"description"`
	Enabled     bool        `json:"enabled"`
	Domains     []DomainRef `json:"domains"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type Domain struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	IncludePath string    `json:"include_path"`
	Enabled     bool      `json:"enabled"`
	IPCount     int       `json:"ip_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	IPAddress string    `json:"ip_address"`
	Domain    string    `json:"domain"`
	Status    string    `json:"status"`
	Details   string    `json:"details"`
}

type Deployment struct {
	ID           int64     `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	Username     string    `json:"username"`
	Status       string    `json:"status"` // success | failed
	DomainsCount int       `json:"domains_count"`
	ChangedCount int       `json:"changed_count"`
	Error        string    `json:"error"`
	Output       string    `json:"output"`
	Warnings     []string  `json:"warnings,omitempty"` // not persisted
}

func Unix(sec int64) time.Time { return time.Unix(sec, 0).UTC() }
