// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRoleActionValidator(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expectError bool
	}{
		{
			name:        "valid action find",
			value:       "find",
			expectError: false,
		},
		{
			name:        "valid action insert",
			value:       "insert",
			expectError: false,
		},
		{
			name:        "valid action update",
			value:       "update",
			expectError: false,
		},
		{
			name:        "valid action remove",
			value:       "remove",
			expectError: false,
		},
		{
			name:        "valid action createCollection",
			value:       "createCollection",
			expectError: false,
		},
		{
			name:        "invalid action",
			value:       "invalidAction",
			expectError: true,
		},
		{
			name:        "empty action",
			value:       "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := ValidRoleAction()
			req := validator.StringRequest{
				Path:        path.Root("test"),
				ConfigValue: types.StringValue(tt.value),
			}
			resp := &validator.StringResponse{}

			v.ValidateString(context.Background(), req, resp)

			if tt.expectError && !resp.Diagnostics.HasError() {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && resp.Diagnostics.HasError() {
				t.Errorf("unexpected error: %v", resp.Diagnostics)
			}
		})
	}
}

func TestGetValidActions(t *testing.T) {
	actions := GetValidActions()
	if len(actions) == 0 {
		t.Error("expected valid actions list to not be empty")
	}

	// Check that common actions are present
	expectedActions := []string{"find", "insert", "update", "remove", "createCollection"}
	for _, expected := range expectedActions {
		found := false
		for _, action := range actions {
			if action == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected action %s not found in valid actions", expected)
		}
	}
}
