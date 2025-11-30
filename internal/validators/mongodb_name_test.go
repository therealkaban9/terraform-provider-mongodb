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

func TestMongoDBNameValidator(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expectError bool
	}{
		{
			name:        "valid name",
			value:       "my_database",
			expectError: false,
		},
		{
			name:        "valid name with numbers",
			value:       "database123",
			expectError: false,
		},
		{
			name:        "valid name with hyphens",
			value:       "my-database",
			expectError: false,
		},
		{
			name:        "empty name",
			value:       "",
			expectError: true,
		},
		{
			name:        "reserved name admin",
			value:       "admin",
			expectError: true,
		},
		{
			name:        "reserved name local",
			value:       "local",
			expectError: true,
		},
		{
			name:        "reserved name config",
			value:       "config",
			expectError: true,
		},
		{
			name:        "name with spaces",
			value:       "my database",
			expectError: true,
		},
		{
			name:        "name with special chars",
			value:       "my@database",
			expectError: true,
		},
		{
			name:        "name too long",
			value:       "a123456789012345678901234567890123456789012345678901234567890123456",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := ValidMongoDBName()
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
