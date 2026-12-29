package services

import (
	"database/sql"
	"log"
	"time"

	"nginx-whitelist-manager/internal/models"
)

type AuditService struct{ db *sql.DB }

// Log never fails the caller: a broken audit write is logged to stderr instead.
func (s *AuditService) Log(e models.AuditLog) {
	if e.Status == "" {
		e.Status = "success"
	}
	_, err := s.db.Exec(`INSERT INTO audit_logs (created_at, username, action, ip_address, domain, status, details)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, time.Now().Unix(), e.Username, e.Action, e.IPAddress, e.Domain, e.Status, e.Details)
	if err != nil {
		log.Printf("audit log write failed: %v", err)
	}
}

func (s *AuditService) List(limit, offset int, q string) ([]models.AuditLog, int, error) {
	const where = ` WHERE (? = '' OR instr(lower(username||' '||action||' '||ip_address||' '||domain||' '||status||' '||details), lower(?)) > 0)`
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_logs`+where, q, q).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Query(`SELECT id, created_at, username, action, ip_address, domain, status, details
		FROM audit_logs`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, q, q, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.AuditLog{}
	for rows.Next() {
		var l models.AuditLog
		var ts int64
		if err := rows.Scan(&l.ID, &ts, &l.Username, &l.Action, &l.IPAddress, &l.Domain, &l.Status, &l.Details); err != nil {
			return nil, 0, err
		}
		l.CreatedAt = models.Unix(ts)
		out = append(out, l)
	}
	return out, total, rows.Err()
}

func auditLogin(user, status, details string) models.AuditLog {
	action := "auth.login"
	if details == "logout" {
		action, details = "auth.logout", ""
	} else if details == "password changed" {
		action, details = "auth.password", ""
	}
	return models.AuditLog{Username: user, Action: action, Status: status, Details: details}
}
