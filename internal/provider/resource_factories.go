// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-provider-mongodb/internal/resources"
)

// NewDatabaseResource creates a new database resource
func NewDatabaseResource() resource.Resource {
	return resources.NewDatabaseResource()
}

// NewUserResource creates a new user resource
func NewUserResource() resource.Resource {
	return resources.NewUserResource()
}

// NewRoleResource creates a new role resource
func NewRoleResource() resource.Resource {
	return resources.NewRoleResource()
}
