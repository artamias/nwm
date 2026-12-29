package services

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Session struct {
	UserID    int64
	Username  string
	CSRFToken string
	TokenHash string
}

type AuthService struct {
	db    *sql.DB
	ttl   time.Duration
	dummy []byte // compared against when the user does not exist, to keep timing even
	audit *AuditService
}

func NewAuthService(db *sql.DB, ttl time.Duration, audit *AuditService) *AuthService {
	h, _ := bcrypt.GenerateFromPassword([]byte(randomToken()), bcrypt.DefaultCost)
	return &AuthService{db: db, ttl: ttl, dummy: h, audit: audit}
}

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func validatePassword(pw string) error {
	if len(pw) < 10 {
		return invalid("password must be at least 10 characters")
	}
	if len(pw) > 72 {
		return invalid("password must be at most 72 bytes")
	}
	return nil
}

// EnsureAdmin creates the first user from ADMIN_USERNAME/ADMIN_PASSWORD when no user exists.
func (s *AuthService) EnsureAdmin(username, password string) (bool, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	if password == "" {
		return false, errors.New("no users exist: set ADMIN_PASSWORD (and optionally ADMIN_USERNAME) for the first start")
	}
	if err := validatePassword(password); err != nil {
		return false, fmt.Errorf("ADMIN_PASSWORD: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}
	_, err = s.db.Exec(`INSERT INTO users (username, password_hash, created_at) VALUES (?, ?, ?)`,
		strings.TrimSpace(username), string(hash), time.Now().Unix())
	return err == nil, err
}

func (s *AuthService) Login(username, password string) (string, *Session, error) {
	username = strings.TrimSpace(username)
	bad := &Error{KindUnauthorized, "invalid username or password"}
	var id int64
	var hash string
	err := s.db.QueryRow(`SELECT id, password_hash FROM users WHERE username = ?`, username).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(s.dummy, []byte(password))
		s.audit.Log(auditLogin(username, "failed", "unknown user"))
		return "", nil, bad
	}
	if err != nil {
		return "", nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		s.audit.Log(auditLogin(username, "failed", "wrong password"))
		return "", nil, bad
	}
	token, csrf := randomToken(), randomToken()
	_, err = s.db.Exec(`INSERT INTO sessions (token_hash, user_id, csrf_token, expires_at) VALUES (?, ?, ?, ?)`,
		hashToken(token), id, csrf, time.Now().Add(s.ttl).Unix())
	if err != nil {
		return "", nil, err
	}
	s.audit.Log(auditLogin(username, "success", ""))
	return token, &Session{UserID: id, Username: username, CSRFToken: csrf, TokenHash: hashToken(token)}, nil
}

func (s *AuthService) Lookup(token string) (*Session, error) {
	h := hashToken(token)
	sess := &Session{TokenHash: h}
	err := s.db.QueryRow(`SELECT s.user_id, u.username, s.csrf_token FROM sessions s
		JOIN users u ON u.id = s.user_id WHERE s.token_hash = ? AND s.expires_at > ?`, h, time.Now().Unix()).
		Scan(&sess.UserID, &sess.Username, &sess.CSRFToken)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &Error{KindUnauthorized, "session expired, please sign in again"}
	}
	return sess, err
}

func (s *AuthService) Logout(sess *Session) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, sess.TokenHash)
	s.audit.Log(auditLogin(sess.Username, "success", "logout"))
	return err
}

// ChangePassword verifies the current password and revokes all other sessions.
func (s *AuthService) ChangePassword(sess *Session, current, next string) error {
	if err := validatePassword(next); err != nil {
		return err
	}
	var hash string
	if err := s.db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, sess.UserID).Scan(&hash); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(current)) != nil {
		return invalid("current password is incorrect")
	}
	nh, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, string(nh), sess.UserID); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM sessions WHERE user_id = ? AND token_hash != ?`, sess.UserID, sess.TokenHash); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.audit.Log(auditLogin(sess.Username, "success", "password changed"))
	return nil
}

func (s *AuthService) PurgeExpired() {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now().Unix())
}
