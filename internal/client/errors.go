// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrDatabaseNotFound  = errors.New("database not found")
	ErrUserNotFound      = errors.New("user not found")
	ErrRoleNotFound      = errors.New("role not found")
	ErrDatabaseExists    = errors.New("database already exists")
	ErrUserExists        = errors.New("user already exists")
	ErrRoleExists        = errors.New("role already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrConnectionFailed  = errors.New("connection failed")
)

// IsNotFoundError checks if error is a not found error
func IsNotFoundError(err error) bool {
	return errors.Is(err, ErrDatabaseNotFound) ||
		errors.Is(err, ErrUserNotFound) ||
		errors.Is(err, ErrRoleNotFound) ||
		errors.Is(err, mongo.ErrNoDocuments)
}

// IsDuplicateKeyError checks if error is a duplicate key error
func IsDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}

	var writeErr mongo.WriteException
	if errors.As(err, &writeErr) {
		for _, we := range writeErr.WriteErrors {
			if we.Code == 11000 { // Duplicate key error code
				return true
			}
		}
	}

	return errors.Is(err, ErrDatabaseExists) ||
		errors.Is(err, ErrUserExists) ||
		errors.Is(err, ErrRoleExists)
}

// IsAuthError checks if error is an authentication error
func IsAuthError(err error) bool {
	if err == nil {
		return false
	}

	var cmdErr mongo.CommandError
	if errors.As(err, &cmdErr) {
		// Authentication errors typically have codes 13 (Unauthorized) or 18 (AuthenticationFailed)
		return cmdErr.Code == 13 || cmdErr.Code == 18
	}

	return errors.Is(err, ErrInvalidCredentials)
}

// IsConnectionError checks if error is a connection error
func IsConnectionError(err error) bool {
	if err == nil {
		return false
	}

	return errors.Is(err, mongo.ErrClientDisconnected) ||
		errors.Is(err, ErrConnectionFailed)
}

// WrapError wraps MongoDB errors with context
func WrapError(operation string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s: %w", operation, err)
}
