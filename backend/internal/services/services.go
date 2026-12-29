package services

import (
	"database/sql"

	"nginx-whitelist-manager/internal/config"
	"nginx-whitelist-manager/internal/nginx"
)

type Services struct {
	Auth    *AuthService
	IPs     *IPService
	Domains *DomainService
	Audit   *AuditService
	Deploy  *DeployService
}

func New(cfg *config.Config, db *sql.DB, dep *nginx.Deployer) *Services {
	audit := &AuditService{db: db}
	return &Services{
		Audit:   audit,
		Auth:    NewAuthService(db, cfg.SessionTTL, audit),
		IPs:     &IPService{db: db, audit: audit},
		Domains: &DomainService{db: db, audit: audit, dir: cfg.WhitelistDir},
		Deploy:  &DeployService{db: db, dep: dep, audit: audit},
	}
}
