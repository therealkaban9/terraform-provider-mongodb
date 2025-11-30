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

func TestConnectionStringValidator(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expectError bool
	}{
		{
			name:        "valid mongodb connection string",
			value:       "mongodb://localhost:27017",
			expectError: false,
		},
		{
			name:        "valid mongodb+srv connection string",
			value:       "mongodb+srv://cluster.mongodb.net",
			expectError: false,
		},
		{
			name:        "valid with auth",
			value:       "mongodb://user:pass@localhost:27017",
			expectError: false,
		},
		{
			name:        "empty string",
			value:       "",
			expectError: true,
		},
		{
			name:        "invalid protocol",
			value:       "http://localhost:27017",
			expectError: true,
		},
		{
			name:        "protocol only",
			value:       "mongodb://",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := ValidConnectionString()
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
