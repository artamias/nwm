package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"nginx-whitelist-manager/internal/models"
	"nginx-whitelist-manager/internal/nginx"
)

type DeployService struct {
	db    *sql.DB
	dep   *nginx.Deployer
	audit *AuditService
}

// Targets returns one include file per enabled domain with its enabled IPs.
// Disabled domains are not managed: their include file is left untouched.
func (s *DeployService) Targets() ([]nginx.Target, error) {
	rows, err := s.db.Query(`SELECT id, name, include_path FROM domains WHERE enabled = 1 ORDER BY name`)
	if err != nil {
		return nil, err
	}
	var ids []int64
	var out []nginx.Target
	for rows.Next() {
		var id int64
		var t nginx.Target
		if err := rows.Scan(&id, &t.Domain, &t.Path); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for i, id := range ids {
		ar, err := s.db.Query(`SELECT i.address FROM ips i JOIN ip_domains x ON x.ip_id = i.id
			WHERE x.domain_id = ? AND i.enabled = 1 ORDER BY i.id`, id)
		if err != nil {
			return nil, err
		}
		for ar.Next() {
			var a string
			if err := ar.Scan(&a); err != nil {
				ar.Close()
				return nil, err
			}
			out[i].Addresses = append(out[i].Addresses, a)
		}
		err = ar.Err()
		ar.Close()
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *DeployService) Preview() ([]nginx.Preview, error) {
	t, err := s.Targets()
	if err != nil {
		return nil, err
	}
	return s.dep.Preview(t), nil
}

type NginxStatus struct {
	ConfigOK         bool      `json:"config_ok"`
	Output           string    `json:"output"`
	CheckedAt        time.Time `json:"checked_at"`
	DeployInProgress bool      `json:"deploy_in_progress"`
}

func (s *DeployService) Status() NginxStatus {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	out, err := s.dep.Test(ctx)
	if err != nil && out == "" {
		out = err.Error()
	}
	return NginxStatus{ConfigOK: err == nil, Output: out, CheckedAt: time.Now().UTC(), DeployInProgress: s.dep.Busy()}
}

// Apply deploys the current database state. A failed deployment is recorded and
// returned as a KindDeploy error carrying the real nginx output.
func (s *DeployService) Apply(actor string) (*models.Deployment, error) {
	targets, err := s.Targets()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	res, applyErr := s.dep.Apply(ctx, targets)
	if errors.Is(applyErr, nginx.ErrBusy) {
		return nil, conflict(applyErr.Error())
	}

	dep := &models.Deployment{Username: actor, Status: "success", DomainsCount: len(targets), CreatedAt: time.Now().UTC()}
	if res != nil {
		dep.ChangedCount, dep.Output, dep.Warnings = len(res.Changed), res.Output, res.Warnings
	}
	if applyErr != nil {
		dep.Status, dep.Error = "failed", applyErr.Error()
	}
	r, err := s.db.Exec(`INSERT INTO deployments (created_at, username, status, domains_count, changed_count, error, output)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, dep.CreatedAt.Unix(), actor, dep.Status, dep.DomainsCount, dep.ChangedCount, dep.Error, dep.Output)
	if err == nil {
		dep.ID, _ = r.LastInsertId()
	}
	log := models.AuditLog{Username: actor, Action: "nginx.apply", Status: dep.Status}
	if res != nil {
		log.Domain = strings.Join(res.Changed, ", ")
	}
	if applyErr != nil {
		log.Details = dep.Error
	} else {
		log.Details = fmt.Sprintf("%d domain(s) deployed, %d changed", dep.DomainsCount, dep.ChangedCount)
	}
	s.audit.Log(log)

	if applyErr != nil {
		return dep, &Error{KindDeploy, dep.Error}
	}
	return dep, nil
}

func (s *DeployService) History(limit int) ([]models.Deployment, error) {
	return s.queryDeployments(``, limit)
}

func (s *DeployService) lastSuccess() (*models.Deployment, error) {
	l, err := s.queryDeployments(`WHERE status = 'success'`, 1)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return &l[0], nil
}

func (s *DeployService) queryDeployments(where string, limit int) ([]models.Deployment, error) {
	rows, err := s.db.Query(`SELECT id, created_at, username, status, domains_count, changed_count, error, output
		FROM deployments `+where+` ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Deployment{}
	for rows.Next() {
		var d models.Deployment
		var ts int64
		if err := rows.Scan(&d.ID, &ts, &d.Username, &d.Status, &d.DomainsCount, &d.ChangedCount, &d.Error, &d.Output); err != nil {
			return nil, err
		}
		d.CreatedAt = models.Unix(ts)
		out = append(out, d)
	}
	return out, rows.Err()
}

type Dashboard struct {
	TotalIPs         int                `json:"total_ips"`
	ActiveIPs        int                `json:"active_ips"`
	TotalDomains     int                `json:"total_domains"`
	EnabledDomains   int                `json:"enabled_domains"`
	PendingDomains   int                `json:"pending_domains"`
	DeployInProgress bool               `json:"deploy_in_progress"`
	LastSuccess      *models.Deployment `json:"last_success"`
	LastDeployment   *models.Deployment `json:"last_deployment"`
}

func (s *DeployService) Dashboard() (*Dashboard, error) {
	d := &Dashboard{DeployInProgress: s.dep.Busy()}
	err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(enabled), 0) FROM ips`).Scan(&d.TotalIPs, &d.ActiveIPs)
	if err != nil {
		return nil, err
	}
	err = s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(enabled), 0) FROM domains`).Scan(&d.TotalDomains, &d.EnabledDomains)
	if err != nil {
		return nil, err
	}
	previews, err := s.Preview()
	if err != nil {
		return nil, err
	}
	for _, p := range previews {
		if !p.InSync {
			d.PendingDomains++
		}
	}
	if d.LastSuccess, err = s.lastSuccess(); err != nil {
		return nil, err
	}
	last, err := s.queryDeployments(``, 1)
	if err != nil {
		return nil, err
	}
	if len(last) > 0 {
		d.LastDeployment = &last[0]
	}
	return d, nil
}
