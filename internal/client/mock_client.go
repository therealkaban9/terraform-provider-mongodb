// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"sort"
	"sync"
)

// MockClient implements MongoDBClient for testing
type MockClient struct {
	mu             sync.RWMutex
	databases      map[string]*Database
	users          map[string]*User // key: database/username
	roles          map[string]*Role // key: database/roleName
	pingErr        error
	closeErr       error
	shouldFailNext string // Operation name that should fail next
}

// NewMockClient creates a new mock client
func NewMockClient() *MockClient {
	return &MockClient{
		databases: make(map[string]*Database),
		users:     make(map[string]*User),
		roles:     make(map[string]*Role),
	}
}

func (m *MockClient) CreateDatabase(ctx context.Context, name string, collation *Collation) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "CreateDatabase" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	if _, exists := m.databases[name]; exists {
		return ErrDatabaseExists
	}

	m.databases[name] = &Database{
		Name:      name,
		Collation: collation,
	}
	return nil
}

func (m *MockClient) DeleteDatabase(ctx context.Context, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "DeleteDatabase" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	if _, exists := m.databases[name]; !exists {
		return ErrDatabaseNotFound
	}

	delete(m.databases, name)
	return nil
}

func (m *MockClient) GetDatabase(ctx context.Context, name string) (*Database, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.shouldFailNext == "GetDatabase" {
		m.shouldFailNext = ""
		return nil, ErrConnectionFailed
	}

	db, exists := m.databases[name]
	if !exists {
		return nil, ErrDatabaseNotFound
	}

	return db, nil
}

func (m *MockClient) ListDatabases(ctx context.Context) ([]Database, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	databases := make([]Database, 0, len(m.databases))
	for _, db := range m.databases {
		databases = append(databases, *db)
	}
	return databases, nil
}

func (m *MockClient) CreateUser(ctx context.Context, database, username, password string, roles []UserRole) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "CreateUser" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	key := database + "/" + username
	if _, exists := m.users[key]; exists {
		return ErrUserExists
	}

	m.users[key] = &User{
		Username: username,
		Database: database,
		Roles:    roles,
	}
	return nil
}

func (m *MockClient) UpdateUser(ctx context.Context, database, username string, password *string, roles []UserRole) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "UpdateUser" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	key := database + "/" + username
	user, exists := m.users[key]
	if !exists {
		return ErrUserNotFound
	}

	if roles != nil {
		user.Roles = roles
	}
	return nil
}

func (m *MockClient) DeleteUser(ctx context.Context, database, username string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "DeleteUser" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	key := database + "/" + username
	if _, exists := m.users[key]; !exists {
		return ErrUserNotFound
	}

	delete(m.users, key)
	return nil
}

func (m *MockClient) GetUser(ctx context.Context, database, username string) (*User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.shouldFailNext == "GetUser" {
		m.shouldFailNext = ""
		return nil, ErrConnectionFailed
	}

	key := database + "/" + username
	user, exists := m.users[key]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (m *MockClient) CreateRole(ctx context.Context, database, roleName string, privileges []Privilege, inheritedRoles []RoleRef) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "CreateRole" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	key := database + "/" + roleName
	if _, exists := m.roles[key]; exists {
		return ErrRoleExists
	}

	m.roles[key] = &Role{
		Name:           roleName,
		Database:       database,
		Privileges:     privileges,
		InheritedRoles: inheritedRoles,
	}
	return nil
}

func (m *MockClient) UpdateRole(ctx context.Context, database, roleName string, privileges []Privilege, inheritedRoles []RoleRef) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "UpdateRole" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	key := database + "/" + roleName
	role, exists := m.roles[key]
	if !exists {
		return ErrRoleNotFound
	}

	role.Privileges = privileges
	role.InheritedRoles = inheritedRoles
	return nil
}

func (m *MockClient) DeleteRole(ctx context.Context, database, roleName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFailNext == "DeleteRole" {
		m.shouldFailNext = ""
		return ErrConnectionFailed
	}

	key := database + "/" + roleName
	if _, exists := m.roles[key]; !exists {
		return ErrRoleNotFound
	}

	delete(m.roles, key)
	return nil
}

func (m *MockClient) GetRole(ctx context.Context, database, roleName string) (*Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.shouldFailNext == "GetRole" {
		m.shouldFailNext = ""
		return nil, ErrConnectionFailed
	}

	key := database + "/" + roleName
	role, exists := m.roles[key]
	if !exists {
		return nil, ErrRoleNotFound
	}

	// Create a copy with sorted actions
	sortedPrivileges := make([]Privilege, len(role.Privileges))
	for i, priv := range role.Privileges {
		actions := make([]string, len(priv.Actions))
		copy(actions, priv.Actions)
		sort.Strings(actions)
		sortedPrivileges[i] = Privilege{
			Resource: priv.Resource,
			Actions:  actions,
		}
	}

	return &Role{
		Name:           role.Name,
		Database:       role.Database,
		Privileges:     sortedPrivileges,
		InheritedRoles: role.InheritedRoles,
	}, nil
}

func (m *MockClient) Ping(ctx context.Context) error {
	return m.pingErr
}

func (m *MockClient) Close(ctx context.Context) error {
	return m.closeErr
}

// SetPingError sets the error to return from Ping
func (m *MockClient) SetPingError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pingErr = err
}

// SetCloseError sets the error to return from Close
func (m *MockClient) SetCloseError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closeErr = err
}

// SetShouldFailNext sets which operation should fail next
func (m *MockClient) SetShouldFailNext(operation string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shouldFailNext = operation
}
