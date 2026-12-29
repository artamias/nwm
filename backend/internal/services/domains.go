package services

import (
	"database/sql"
	"errors"
	"time"

	"nginx-whitelist-manager/internal/models"
	"nginx-whitelist-manager/internal/nginx"
)

type DomainService struct {
	db    *sql.DB
	audit *AuditService
	dir   string
}

type DomainInput struct {
	Name        string `json:"name"`
	IncludePath string `json:"include_path"`
	Enabled     *bool  `json:"enabled"`
}

func (s *DomainService) clean(in DomainInput) (string, string, error) {
	name, err := models.NormalizeDomain(in.Name)
	if err != nil {
		return "", "", invalid("%s", err)
	}
	path, err := nginx.ResolveIncludePath(s.dir, name, in.IncludePath)
	if err != nil {
		return "", "", invalid("%s", err)
	}
	return name, path, nil
}

const domainSelect = `SELECT d.id, d.name, d.include_path, d.enabled, d.created_at, d.updated_at,
	(SELECT COUNT(*) FROM ip_domains x WHERE x.domain_id = d.id) FROM domains d`

func scanDomain(sc interface{ Scan(...any) error }) (models.Domain, error) {
	var d models.Domain
	var en int
	var c, u int64
	err := sc.Scan(&d.ID, &d.Name, &d.IncludePath, &en, &c, &u, &d.IPCount)
	d.Enabled, d.CreatedAt, d.UpdatedAt = en == 1, models.Unix(c), models.Unix(u)
	return d, err
}

func (s *DomainService) List() ([]models.Domain, error) {
	rows, err := s.db.Query(domainSelect + ` ORDER BY d.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Domain{}
	for rows.Next() {
		d, err := scanDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *DomainService) Get(id int64) (*models.Domain, error) {
	d, err := scanDomain(s.db.QueryRow(domainSelect+` WHERE d.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("domain")
	}
	return &d, err
}

func (s *DomainService) Create(actor string, in DomainInput) (*models.Domain, error) {
	name, path, err := s.clean(in)
	if err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	res, err := s.db.Exec(`INSERT INTO domains (name, include_path, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, path, b2i(in.Enabled == nil || *in.Enabled), now, now)
	if isUnique(err) {
		return nil, conflict("a domain with this name or include file already exists")
	}
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	s.audit.Log(models.AuditLog{Username: actor, Action: "domain.create", Domain: name, Details: path})
	return s.Get(id)
}

func (s *DomainService) Update(actor string, id int64, in DomainInput) (*models.Domain, error) {
	name, path, err := s.clean(in)
	if err != nil {
		return nil, err
	}
	var enabled any
	if in.Enabled != nil {
		enabled = b2i(*in.Enabled)
	}
	res, err := s.db.Exec(`UPDATE domains SET name = ?, include_path = ?, enabled = COALESCE(?, enabled), updated_at = ? WHERE id = ?`,
		name, path, enabled, time.Now().Unix(), id)
	if isUnique(err) {
		return nil, conflict("a domain with this name or include file already exists")
	}
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("domain")
	}
	s.audit.Log(models.AuditLog{Username: actor, Action: "domain.update", Domain: name, Details: path})
	return s.Get(id)
}

func (s *DomainService) Delete(actor string, id int64) error {
	d, err := s.Get(id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM domains WHERE id = ?`, id); err != nil {
		return err
	}
	s.audit.Log(models.AuditLog{Username: actor, Action: "domain.delete", Domain: d.Name, Details: "include file left on disk: " + d.IncludePath})
	return nil
}
