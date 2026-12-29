// Package services contains the business logic and all SQL.
package services

import (
	"fmt"
	"strings"
)

type Kind int

const (
	KindInvalid Kind = iota + 1
	KindNotFound
	KindConflict
	KindUnauthorized
	KindDeploy
)

// Error is a user-facing error; the API maps Kind to an HTTP status.
type Error struct {
	Kind Kind
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func invalid(format string, a ...any) error {
	return &Error{KindInvalid, fmt.Sprintf(format, a...)}
}
func notFound(what string) error { return &Error{KindNotFound, what + " not found"} }
func conflict(msg string) error  { return &Error{KindConflict, msg} }

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
