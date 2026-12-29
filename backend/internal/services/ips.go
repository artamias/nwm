package services

import (
	"database/sql"
	"strings"
	"time"

	"nginx-whitelist-manager/internal/models"
)

type IPService struct {
	db    *sql.DB
	audit *AuditService
}

type IPInput struct {
	Address     string  `json:"address"`
	Description string  `json:"description"`
	Enabled     *bool   `json:"enabled"`
	DomainIDs   []int64 `json:"domain_ids"`
}

func (in *IPInput) clean() (string, string, error) {
	addr, err := models.NormalizeAddress(in.Address)
	if err != nil {
		return "", "", invalid("%s", err)
	}
	desc := strings.TrimSpace(in.Description)
	if len(desc) > 500 {
		return "", "", invalid("description must be at most 500 characters")
	}
	return addr, desc, nil
}

// query loads IPs (all, or a single one when id > 0) together with their domains.
func (s *IPService) query(id int64) ([]models.IP, error) {
	q := `SELECT id, address, description, enabled, created_at, updated_at FROM ips`
	aq := `SELECT x.ip_id, d.id, d.name FROM ip_domains x JOIN domains d ON d.id = x.domain_id`
	var args []any
	if id > 0 {
		q += ` WHERE id = ?`
		aq += ` WHERE x.ip_id = ?`
		args = []any{id}
	}
	q += ` ORDER BY id DESC`
	aq += ` ORDER BY d.name`

	out := []models.IP{}
	idx := map[int64]int{}
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var ip models.IP
		var en int
		var c, u int64
		if err := rows.Scan(&ip.ID, &ip.Address, &ip.Description, &en, &c, &u); err != nil {
			rows.Close()
			return nil, err
		}
		ip.Enabled, ip.CreatedAt, ip.UpdatedAt = en == 1, models.Unix(c), models.Unix(u)
		ip.Domains = []models.DomainRef{}
		idx[ip.ID] = len(out)
		out = append(out, ip)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	rows, err = s.db.Query(aq, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ipID int64
		var d models.DomainRef
		if err := rows.Scan(&ipID, &d.ID, &d.Name); err != nil {
			return nil, err
		}
		if i, ok := idx[ipID]; ok {
			out[i].Domains = append(out[i].Domains, d)
		}
	}
	return out, rows.Err()
}

func (s *IPService) List() ([]models.IP, error) { return s.query(0) }

func (s *IPService) Get(id int64) (*models.IP, error) {
	items, err := s.query(id)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, notFound("IP address")
	}
	return &items[0], nil
}

func domainNames(ip *models.IP) string {
	names := make([]string, len(ip.Domains))
	for i, d := range ip.Domains {
		names[i] = d.Name
	}
	return strings.Join(names, ", ")
}

func setIPDomains(tx *sql.Tx, ipID int64, ids []int64) error {
	if _, err := tx.Exec(`DELETE FROM ip_domains WHERE ip_id = ?`, ipID); err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		res, err := tx.Exec(`INSERT INTO ip_domains (ip_id, domain_id) SELECT ?, id FROM domains WHERE id = ?`, ipID, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return invalid("domain %d does not exist", id)
		}
	}
	return nil
}

func (s *IPService) Create(actor string, in IPInput) (*models.IP, error) {
	addr, desc, err := in.clean()
	if err != nil {
		return nil, err
	}
	enabled := in.Enabled == nil || *in.Enabled
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	res, err := tx.Exec(`INSERT INTO ips (address, description, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		addr, desc, b2i(enabled), now, now)
	if isUnique(err) {
		return nil, conflict(addr + " is already in the whitelist")
	}
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	if err := setIPDomains(tx, id, in.DomainIDs); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	ip, err := s.Get(id)
	if err == nil {
		s.audit.Log(models.AuditLog{Username: actor, Action: "ip.create", IPAddress: addr, Domain: domainNames(ip)})
	}
	return ip, err
}

func (s *IPService) Update(actor string, id int64, in IPInput) (*models.IP, error) {
	addr, desc, err := in.clean()
	if err != nil {
		return nil, err
	}
	var enabled any
	if in.Enabled != nil {
		enabled = b2i(*in.Enabled)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE ips SET address = ?, description = ?, enabled = COALESCE(?, enabled), updated_at = ? WHERE id = ?`,
		addr, desc, enabled, time.Now().Unix(), id)
	if isUnique(err) {
		return nil, conflict(addr + " is already in the whitelist")
	}
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("IP address")
	}
	if err := setIPDomains(tx, id, in.DomainIDs); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	ip, err := s.Get(id)
	if err == nil {
		state := map[bool]string{true: "enabled", false: "disabled"}[ip.Enabled]
		s.audit.Log(models.AuditLog{Username: actor, Action: "ip.update", IPAddress: addr, Domain: domainNames(ip), Details: "status: " + state})
	}
	return ip, err
}

func (s *IPService) Delete(actor string, id int64) error {
	ip, err := s.Get(id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM ips WHERE id = ?`, id); err != nil {
		return err
	}
	s.audit.Log(models.AuditLog{Username: actor, Action: "ip.delete", IPAddress: ip.Address, Domain: domainNames(ip)})
	return nil
}
