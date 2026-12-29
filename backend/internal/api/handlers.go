package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"nginx-whitelist-manager/internal/services"
)

// ---- auth ---------------------------------------------------------------------

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func sessionPayload(sess *services.Session) map[string]any {
	return map[string]any{
		"user":       map[string]any{"id": sess.UserID, "username": sess.Username},
		"csrf_token": sess.CSRFToken,
	}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		writeError(w, http.StatusForbidden, "cross-origin request rejected")
		return
	}
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	ip := clientIP(r)
	if s.limiter.blocked(ip) {
		writeError(w, http.StatusTooManyRequests, "too many failed sign-in attempts, try again in a few minutes")
		return
	}
	token, sess, err := s.svc.Auth.Login(in.Username, in.Password)
	if err != nil {
		s.limiter.fail(ip)
		s.fail(w, err)
		return
	}
	s.limiter.reset(ip)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true, Secure: s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode, MaxAge: int(s.cfg.SessionTTL / time.Second),
	})
	writeData(w, http.StatusOK, sessionPayload(sess))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	if err := s.svc.Auth.Logout(sess); err != nil {
		s.fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", HttpOnly: true, Secure: s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode, MaxAge: -1})
	writeData(w, http.StatusOK, "signed out")
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	writeData(w, http.StatusOK, sessionPayload(sess))
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := s.svc.Auth.ChangePassword(sess, in.Current, in.New); err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, "password changed")
}

// ---- dashboard & settings ---------------------------------------------------------

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	d, err := s.svc.Deploy.Dashboard()
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, d)
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	prefix := ""
	if s.cfg.UseSudo {
		prefix = "sudo -n "
	}
	writeData(w, http.StatusOK, map[string]any{
		"whitelist_dir":     s.cfg.WhitelistDir,
		"test_command":      prefix + s.cfg.NginxBin + " -t",
		"reload_command":    prefix + s.cfg.SystemctlBin + " reload nginx",
		"session_ttl_hours": int(s.cfg.SessionTTL / time.Hour),
	})
}

// ---- IPs ------------------------------------------------------------------------------

func (s *Server) listIPs(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	items, err := s.svc.IPs.List()
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, items)
}

func (s *Server) getIP(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ip, err := s.svc.IPs.Get(id)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, ip)
}

func (s *Server) createIP(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	var in services.IPInput
	if !decode(w, r, &in) {
		return
	}
	ip, err := s.svc.IPs.Create(sess.Username, in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusCreated, ip)
}

func (s *Server) updateIP(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in services.IPInput
	if !decode(w, r, &in) {
		return
	}
	ip, err := s.svc.IPs.Update(sess.Username, id, in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, ip)
}

func (s *Server) deleteIP(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.svc.IPs.Delete(sess.Username, id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- domains ------------------------------------------------------------------------------

func (s *Server) listDomains(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	items, err := s.svc.Domains.List()
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, items)
}

func (s *Server) createDomain(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	var in services.DomainInput
	if !decode(w, r, &in) {
		return
	}
	d, err := s.svc.Domains.Create(sess.Username, in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusCreated, d)
}

func (s *Server) updateDomain(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in services.DomainInput
	if !decode(w, r, &in) {
		return
	}
	d, err := s.svc.Domains.Update(sess.Username, id, in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, d)
}

func (s *Server) deleteDomain(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.svc.Domains.Delete(sess.Username, id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- nginx ----------------------------------------------------------------------------------

func (s *Server) nginxStatus(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	writeData(w, http.StatusOK, s.svc.Deploy.Status())
}

func (s *Server) nginxPreview(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	p, err := s.svc.Deploy.Preview()
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, p)
}

func (s *Server) nginxApply(w http.ResponseWriter, r *http.Request, sess *services.Session) {
	dep, err := s.svc.Deploy.Apply(sess.Username)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, dep)
}

func queryInt(r *http.Request, key string, def, max int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || n < 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

func (s *Server) nginxHistory(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	h, err := s.svc.Deploy.History(max(queryInt(r, "limit", 20, 100), 1))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeData(w, http.StatusOK, h)
}

// ---- audit ------------------------------------------------------------------------------------

func (s *Server) auditLogs(w http.ResponseWriter, r *http.Request, _ *services.Session) {
	limit := max(queryInt(r, "limit", 50, 200), 1)
	items, total, err := s.svc.Audit.List(limit, queryInt(r, "offset", 0, 1<<30), strings.TrimSpace(r.URL.Query().Get("q")))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "total": total})
}
