// Package errors defines the stable error envelope shared by every
// module. Modules keep their own error codes; the envelope is common.
package errors

import "fmt"

// AppError is a module-scoped error. Code is stable across releases
// (e.g. "identity.tenant_missing"); Message is safe to show to clients.
type AppError struct {
	Code    string
	Module  string
	Status  int
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// New builds a module error.
func New(module, code string, status int, message string) *AppError {
	return &AppError{Code: code, Module: module, Status: status, Message: message}
}
