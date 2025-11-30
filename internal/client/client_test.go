// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"testing"
)

func TestMockClientDatabaseOperations(t *testing.T) {
	ctx := context.Background()
	mockClient := NewMockClient()

	// Test CreateDatabase
	t.Run("CreateDatabase", func(t *testing.T) {
		err := mockClient.CreateDatabase(ctx, "testdb", nil)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Try to create duplicate
		err = mockClient.CreateDatabase(ctx, "testdb", nil)
		if err != ErrDatabaseExists {
			t.Fatalf("expected ErrDatabaseExists, got %v", err)
		}
	})

	// Test GetDatabase
	t.Run("GetDatabase", func(t *testing.T) {
		db, err := mockClient.GetDatabase(ctx, "testdb")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if db.Name != "testdb" {
			t.Fatalf("expected database name 'testdb', got '%s'", db.Name)
		}

		// Try to get non-existent database
		_, err = mockClient.GetDatabase(ctx, "nonexistent")
		if err != ErrDatabaseNotFound {
			t.Fatalf("expected ErrDatabaseNotFound, got %v", err)
		}
	})

	// Test ListDatabases
	t.Run("ListDatabases", func(t *testing.T) {
		dbs, err := mockClient.ListDatabases(ctx)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(dbs) != 1 {
			t.Fatalf("expected 1 database, got %d", len(dbs))
		}
	})

	// Test DeleteDatabase
	t.Run("DeleteDatabase", func(t *testing.T) {
		err := mockClient.DeleteDatabase(ctx, "testdb")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Verify it's deleted
		_, err = mockClient.GetDatabase(ctx, "testdb")
		if err != ErrDatabaseNotFound {
			t.Fatalf("expected ErrDatabaseNotFound after delete, got %v", err)
		}
	})
}

func TestMockClientUserOperations(t *testing.T) {
	ctx := context.Background()
	mockClient := NewMockClient()

	roles := []UserRole{
		{Role: "readWrite", Database: "testdb"},
	}

	// Test CreateUser
	t.Run("CreateUser", func(t *testing.T) {
		err := mockClient.CreateUser(ctx, "testdb", "testuser", "password", roles)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Try to create duplicate
		err = mockClient.CreateUser(ctx, "testdb", "testuser", "password", roles)
		if err != ErrUserExists {
			t.Fatalf("expected ErrUserExists, got %v", err)
		}
	})

	// Test GetUser
	t.Run("GetUser", func(t *testing.T) {
		user, err := mockClient.GetUser(ctx, "testdb", "testuser")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if user.Username != "testuser" {
			t.Fatalf("expected username 'testuser', got '%s'", user.Username)
		}
		if len(user.Roles) != 1 {
			t.Fatalf("expected 1 role, got %d", len(user.Roles))
		}
	})

	// Test UpdateUser
	t.Run("UpdateUser", func(t *testing.T) {
		newRoles := []UserRole{
			{Role: "read", Database: "testdb"},
			{Role: "read", Database: "otherdb"},
		}
		err := mockClient.UpdateUser(ctx, "testdb", "testuser", nil, newRoles)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		user, err := mockClient.GetUser(ctx, "testdb", "testuser")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(user.Roles) != 2 {
			t.Fatalf("expected 2 roles after update, got %d", len(user.Roles))
		}
	})

	// Test DeleteUser
	t.Run("DeleteUser", func(t *testing.T) {
		err := mockClient.DeleteUser(ctx, "testdb", "testuser")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Verify it's deleted
		_, err = mockClient.GetUser(ctx, "testdb", "testuser")
		if err != ErrUserNotFound {
			t.Fatalf("expected ErrUserNotFound after delete, got %v", err)
		}
	})
}

func TestMockClientRoleOperations(t *testing.T) {
	ctx := context.Background()
	mockClient := NewMockClient()

	privileges := []Privilege{
		{
			Resource: Resource{Database: "testdb", Collection: "users"},
			Actions:  []string{"find", "insert"},
		},
	}

	inheritedRoles := []RoleRef{
		{Role: "read", Database: "testdb"},
	}

	// Test CreateRole
	t.Run("CreateRole", func(t *testing.T) {
		err := mockClient.CreateRole(ctx, "testdb", "customRole", privileges, inheritedRoles)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Try to create duplicate
		err = mockClient.CreateRole(ctx, "testdb", "customRole", privileges, inheritedRoles)
		if err != ErrRoleExists {
			t.Fatalf("expected ErrRoleExists, got %v", err)
		}
	})

	// Test GetRole
	t.Run("GetRole", func(t *testing.T) {
		role, err := mockClient.GetRole(ctx, "testdb", "customRole")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if role.Name != "customRole" {
			t.Fatalf("expected role name 'customRole', got '%s'", role.Name)
		}
		if len(role.Privileges) != 1 {
			t.Fatalf("expected 1 privilege, got %d", len(role.Privileges))
		}
		if len(role.InheritedRoles) != 1 {
			t.Fatalf("expected 1 inherited role, got %d", len(role.InheritedRoles))
		}
	})

	// Test UpdateRole
	t.Run("UpdateRole", func(t *testing.T) {
		newPrivileges := []Privilege{
			{
				Resource: Resource{Database: "testdb", Collection: "users"},
				Actions:  []string{"find", "insert", "update"},
			},
		}
		err := mockClient.UpdateRole(ctx, "testdb", "customRole", newPrivileges, inheritedRoles)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		role, err := mockClient.GetRole(ctx, "testdb", "customRole")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(role.Privileges[0].Actions) != 3 {
			t.Fatalf("expected 3 actions after update, got %d", len(role.Privileges[0].Actions))
		}
	})

	// Test DeleteRole
	t.Run("DeleteRole", func(t *testing.T) {
		err := mockClient.DeleteRole(ctx, "testdb", "customRole")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Verify it's deleted
		_, err = mockClient.GetRole(ctx, "testdb", "customRole")
		if err != ErrRoleNotFound {
			t.Fatalf("expected ErrRoleNotFound after delete, got %v", err)
		}
	})
}

func TestMockClientErrorHandling(t *testing.T) {
	ctx := context.Background()
	mockClient := NewMockClient()

	t.Run("ConnectionFailure", func(t *testing.T) {
		mockClient.SetShouldFailNext("CreateDatabase")
		err := mockClient.CreateDatabase(ctx, "testdb", nil)
		if err != ErrConnectionFailed {
			t.Fatalf("expected ErrConnectionFailed, got %v", err)
		}
	})

	t.Run("PingError", func(t *testing.T) {
		mockClient.SetPingError(ErrConnectionFailed)
		err := mockClient.Ping(ctx)
		if err != ErrConnectionFailed {
			t.Fatalf("expected ErrConnectionFailed, got %v", err)
		}
	})
}

func TestGetRoleSortsActions(t *testing.T) {
	mockClient := NewMockClient()
	ctx := context.Background()

	// Create role with unsorted actions
	err := mockClient.CreateRole(ctx, "testdb", "testrole", []Privilege{
		{
			Resource: Resource{Database: "testdb", Collection: "col1"},
			Actions:  []string{"update", "find", "insert"}, // Unsorted
		},
	}, nil)
	if err != nil {
		t.Fatalf("Failed to create role: %v", err)
	}

	// Get role - should return sorted actions
	role, err := mockClient.GetRole(ctx, "testdb", "testrole")
	if err != nil {
		t.Fatalf("Failed to get role: %v", err)
	}

	// Verify actions are sorted
	expectedActions := []string{"find", "insert", "update"}
	if len(role.Privileges) != 1 {
		t.Fatalf("Expected 1 privilege, got %d", len(role.Privileges))
	}

	actions := role.Privileges[0].Actions
	if len(actions) != len(expectedActions) {
		t.Fatalf("Expected %d actions, got %d", len(expectedActions), len(actions))
	}

	for i, action := range expectedActions {
		if actions[i] != action {
			t.Errorf("Expected action[%d] = %s, got %s", i, action, actions[i])
		}
	}
}

func TestErrorHelpers(t *testing.T) {
	t.Run("IsNotFoundError", func(t *testing.T) {
		if !IsNotFoundError(ErrDatabaseNotFound) {
			t.Error("expected ErrDatabaseNotFound to be a not found error")
		}
		if !IsNotFoundError(ErrUserNotFound) {
			t.Error("expected ErrUserNotFound to be a not found error")
		}
		if !IsNotFoundError(ErrRoleNotFound) {
			t.Error("expected ErrRoleNotFound to be a not found error")
		}
		if IsNotFoundError(ErrDatabaseExists) {
			t.Error("expected ErrDatabaseExists to not be a not found error")
		}
	})

	t.Run("IsDuplicateKeyError", func(t *testing.T) {
		if !IsDuplicateKeyError(ErrDatabaseExists) {
			t.Error("expected ErrDatabaseExists to be a duplicate key error")
		}
		if !IsDuplicateKeyError(ErrUserExists) {
			t.Error("expected ErrUserExists to be a duplicate key error")
		}
		if !IsDuplicateKeyError(ErrRoleExists) {
			t.Error("expected ErrRoleExists to be a duplicate key error")
		}
		if IsDuplicateKeyError(ErrDatabaseNotFound) {
			t.Error("expected ErrDatabaseNotFound to not be a duplicate key error")
		}
	})

	t.Run("IsAuthError", func(t *testing.T) {
		if !IsAuthError(ErrInvalidCredentials) {
			t.Error("expected ErrInvalidCredentials to be an auth error")
		}
		if IsAuthError(ErrDatabaseNotFound) {
			t.Error("expected ErrDatabaseNotFound to not be an auth error")
		}
	})

	t.Run("IsConnectionError", func(t *testing.T) {
		if !IsConnectionError(ErrConnectionFailed) {
			t.Error("expected ErrConnectionFailed to be a connection error")
		}
		if IsConnectionError(ErrDatabaseNotFound) {
			t.Error("expected ErrDatabaseNotFound to not be a connection error")
		}
	})
}
