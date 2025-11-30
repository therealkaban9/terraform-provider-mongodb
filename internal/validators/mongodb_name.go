// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var (
	// MongoDB reserved database names
	reservedDatabaseNames = map[string]bool{
		"admin":  true,
		"local":  true,
		"config": true,
	}

	// MongoDB database name regex (no spaces, slashes, or special chars)
	databaseNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// MongoDBNameValidator validates MongoDB database/collection names
type MongoDBNameValidator struct{}

func (v MongoDBNameValidator) Description(ctx context.Context) string {
	return "value must be a valid MongoDB database or collection name"
}

func (v MongoDBNameValidator) MarkdownDescription(ctx context.Context) string {
	return "value must be a valid MongoDB database or collection name (alphanumeric, underscores, and hyphens only, no spaces or special characters)"
}

func (v MongoDBNameValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	// Check for empty string
	if value == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Name",
			"MongoDB name cannot be empty",
		)
		return
	}

	// Check for reserved names
	if reservedDatabaseNames[strings.ToLower(value)] {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Reserved MongoDB Database Name",
			fmt.Sprintf("'%s' is a reserved MongoDB database name and cannot be used", value),
		)
		return
	}

	// Check for invalid characters
	if !databaseNameRegex.MatchString(value) {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Name Format",
			fmt.Sprintf("'%s' contains invalid characters. MongoDB names can only contain alphanumeric characters, underscores, and hyphens", value),
		)
		return
	}

	// Check length (MongoDB limit is 64 characters for database names)
	if len(value) > 64 {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"MongoDB Name Too Long",
			fmt.Sprintf("MongoDB name '%s' is %d characters long, but must be 64 characters or less", value, len(value)),
		)
		return
	}
}

// ValidMongoDBName returns a validator which ensures that the configured
// attribute value is a valid MongoDB database or collection name
func ValidMongoDBName() validator.String {
	return MongoDBNameValidator{}
}
