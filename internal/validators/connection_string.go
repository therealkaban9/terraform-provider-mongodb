// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// ConnectionStringValidator validates MongoDB connection strings
type ConnectionStringValidator struct{}

func (v ConnectionStringValidator) Description(ctx context.Context) string {
	return "value must be a valid MongoDB connection string"
}

func (v ConnectionStringValidator) MarkdownDescription(ctx context.Context) string {
	return "value must be a valid MongoDB connection string starting with `mongodb://` or `mongodb+srv://`"
}

func (v ConnectionStringValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	// Check for empty string
	if value == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Connection String",
			"MongoDB connection string cannot be empty",
		)
		return
	}

	// Check for valid protocol
	if !strings.HasPrefix(value, "mongodb://") && !strings.HasPrefix(value, "mongodb+srv://") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Connection String Protocol",
			fmt.Sprintf("Connection string must start with 'mongodb://' or 'mongodb+srv://', got: %s", value),
		)
		return
	}

	// Basic validation - ensure there's something after the protocol
	protocol := "mongodb://"
	if strings.HasPrefix(value, "mongodb+srv://") {
		protocol = "mongodb+srv://"
	}

	remainder := strings.TrimPrefix(value, protocol)
	if remainder == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Connection String",
			"Connection string must include host information after the protocol",
		)
		return
	}
}

// ValidConnectionString returns a validator which ensures that the configured
// attribute value is a valid MongoDB connection string
func ValidConnectionString() validator.String {
	return ConnectionStringValidator{}
}
