// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var (
	// MongoDB valid role actions
	// https://www.mongodb.com/docs/manual/reference/privilege-actions/
	validActions = map[string]bool{
		// Query and Write Actions
		"find":             true,
		"insert":           true,
		"remove":           true,
		"update":           true,

		// Database Management Actions
		"changeCustomData":     true,
		"changePassword":       true,
		"createCollection":     true,
		"createIndex":          true,
		"createRole":           true,
		"createUser":           true,
		"dropCollection":       true,
		"dropRole":             true,
		"dropUser":             true,
		"dropIndex":            true,
		"emptycapped":          true,
		"enableProfiler":       true,
		"grantRole":            true,
		"killCursors":          true,
		"revokeRole":           true,
		"unlock":               true,
		"viewRole":             true,
		"viewUser":             true,

		// Deployment Management Actions
		"authSchemaUpgrade":           true,
		"cleanupOrphaned":             true,
		"cpuProfiler":                 true,
		"inprog":                      true,
		"invalidateUserCache":         true,
		"killop":                      true,
		"planCacheRead":               true,
		"planCacheWrite":              true,
		"storageDetails":              true,

		// Replication Actions
		"appendOplogNote":   true,
		"replSetConfigure":  true,
		"replSetGetConfig":  true,
		"replSetGetStatus":  true,
		"replSetHeartbeat":  true,
		"replSetStateChange": true,
		"resync":            true,

		// Sharding Actions
		"addShard":                 true,
		"enableSharding":           true,
		"flushRouterConfig":        true,
		"getShardMap":              true,
		"getShardVersion":          true,
		"listShards":               true,
		"moveChunk":                true,
		"removeShard":              true,
		"shardingState":            true,
		"splitChunk":               true,
		"splitVector":              true,

		// Server Administration Actions
		"applicationMessage":       true,
		"closeAllDatabases":        true,
		"connPoolSync":             true,
		"fsync":                    true,
		"getParameter":             true,
		"hostInfo":                 true,
		"logRotate":                true,
		"setParameter":             true,
		"shutdown":                 true,
		"touch":                    true,

		// Diagnostic Actions
		"collStats":                true,
		"connPoolStats":            true,
		"cursorInfo":               true,
		"dbHash":                   true,
		"dbStats":                  true,
		"diagLogging":              true,
		"getCmdLineOpts":           true,
		"getLog":                   true,
		"indexStats":               true,
		"listDatabases":            true,
		"listCollections":          true,
		"listIndexes":              true,
		"netstat":                  true,
		"serverStatus":             true,
		"validate":                 true,
		"top":                      true,

		// Internal Actions
		"anyAction":                true,
		"internal":                 true,
	}
)

// RoleActionValidator validates MongoDB role actions
type RoleActionValidator struct{}

func (v RoleActionValidator) Description(ctx context.Context) string {
	return "value must be a valid MongoDB role action"
}

func (v RoleActionValidator) MarkdownDescription(ctx context.Context) string {
	return "value must be a valid MongoDB role action (e.g., find, insert, update, remove, etc.)"
}

func (v RoleActionValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	// Check for empty string
	if value == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Action",
			"MongoDB action cannot be empty",
		)
		return
	}

	// Check if action is valid
	if !validActions[value] {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid MongoDB Action",
			fmt.Sprintf("'%s' is not a valid MongoDB role action. See MongoDB documentation for valid actions.", value),
		)
		return
	}
}

// ValidRoleAction returns a validator which ensures that the configured
// attribute value is a valid MongoDB role action
func ValidRoleAction() validator.String {
	return RoleActionValidator{}
}

// GetValidActions returns a list of all valid MongoDB actions
func GetValidActions() []string {
	actions := make([]string, 0, len(validActions))
	for action := range validActions {
		actions = append(actions, action)
	}
	return actions
}

// GetValidActionsString returns a comma-separated string of valid actions
func GetValidActionsString() string {
	return strings.Join(GetValidActions(), ", ")
}
