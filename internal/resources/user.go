// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/hashicorp/terraform-provider-mongodb/internal/client"
)

var _ resource.Resource = &UserResource{}
var _ resource.ResourceWithImportState = &UserResource{}

func NewUserResource() resource.Resource {
	return &UserResource{}
}

type UserResource struct {
	client client.MongoDBClient
}

type UserResourceModel struct {
	ID       types.String `tfsdk:"id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	Database types.String `tfsdk:"database"`
	Roles    types.Set    `tfsdk:"roles"`
}

type UserRoleModel struct {
	Role     types.String `tfsdk:"role"`
	Database types.String `tfsdk:"database"`
}

func (r *UserResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *UserResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a MongoDB user with roles and authentication.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "User identifier in format database/username.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"username": schema.StringAttribute{
				Description: "Username for the MongoDB user.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password": schema.StringAttribute{
				Description: "Password for the MongoDB user.",
				Required:    true,
				Sensitive:   true,
			},
			"database": schema.StringAttribute{
				Description: "Authentication database for the user.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"roles": schema.SetNestedBlock{
				Description: "List of roles assigned to the user.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"role": schema.StringAttribute{
							Description: "Name of the role.",
							Required:    true,
						},
						"database": schema.StringAttribute{
							Description: "Database where the role is defined.",
							Required:    true,
						},
					},
				},
			},
		},
	}
}

func (r *UserResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	mongoClient, ok := req.ProviderData.(client.MongoDBClient)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected client.MongoDBClient, got: %T.", req.ProviderData),
		)
		return
	}

	r.client = mongoClient
}

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data UserResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating user", map[string]any{
		"username": data.Username.ValueString(),
		"database": data.Database.ValueString(),
	})

	// Convert roles
	roles, err := r.convertRolesFromModel(ctx, data.Roles)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Roles", err.Error())
		return
	}

	// Create user
	err = r.client.CreateUser(
		ctx,
		data.Database.ValueString(),
		data.Username.ValueString(),
		data.Password.ValueString(),
		roles,
	)

	if err != nil {
		if client.IsDuplicateKeyError(err) {
			resp.Diagnostics.AddError(
				"User Already Exists",
				fmt.Sprintf("User %s already exists in database %s.", data.Username.ValueString(), data.Database.ValueString()),
			)
		} else {
			resp.Diagnostics.AddError("Error Creating User", err.Error())
		}
		return
	}

	// Set ID
	data.ID = types.StringValue(fmt.Sprintf("%s/%s", data.Database.ValueString(), data.Username.ValueString()))

	tflog.Trace(ctx, "Created user resource")

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data UserResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading user", map[string]any{
		"username": data.Username.ValueString(),
		"database": data.Database.ValueString(),
	})

	// Get user
	user, err := r.client.GetUser(ctx, data.Database.ValueString(), data.Username.ValueString())
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading User", err.Error())
		return
	}

	// Update state
	data.ID = types.StringValue(fmt.Sprintf("%s/%s", user.Database, user.Username))
	data.Username = types.StringValue(user.Username)
	data.Database = types.StringValue(user.Database)

	// Convert roles to model
	rolesSet, err := r.convertRolesToModel(ctx, user.Roles)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Roles", err.Error())
		return
	}
	data.Roles = rolesSet

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data UserResourceModel
	var state UserResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating user", map[string]any{
		"username": data.Username.ValueString(),
		"database": data.Database.ValueString(),
	})

	// Convert roles
	roles, err := r.convertRolesFromModel(ctx, data.Roles)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Roles", err.Error())
		return
	}

	// Check if password changed
	var password *string
	if !data.Password.Equal(state.Password) {
		p := data.Password.ValueString()
		password = &p
	}

	// Update user
	err = r.client.UpdateUser(
		ctx,
		data.Database.ValueString(),
		data.Username.ValueString(),
		password,
		roles,
	)

	if err != nil {
		resp.Diagnostics.AddError("Error Updating User", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UserResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting user", map[string]any{
		"username": data.Username.ValueString(),
		"database": data.Database.ValueString(),
	})

	// Delete user
	err := r.client.DeleteUser(ctx, data.Database.ValueString(), data.Username.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Deleting User", err.Error())
		return
	}
}

func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: database/username
	idParts := strings.Split(req.ID, "/")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Expected import ID in format 'database/username', got: %s", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("database"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), idParts[1])...)
}

// Helper functions

func (r *UserResource) convertRolesFromModel(ctx context.Context, rolesSet types.Set) ([]client.UserRole, error) {
	var rolesModels []UserRoleModel
	diags := rolesSet.ElementsAs(ctx, &rolesModels, false)
	if diags.HasError() {
		return nil, fmt.Errorf("error converting roles: %v", diags)
	}

	roles := make([]client.UserRole, len(rolesModels))
	for i, rm := range rolesModels {
		roles[i] = client.UserRole{
			Role:     rm.Role.ValueString(),
			Database: rm.Database.ValueString(),
		}
	}

	return roles, nil
}

func (r *UserResource) convertRolesToModel(ctx context.Context, roles []client.UserRole) (types.Set, error) {
	roleType := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"role":     types.StringType,
			"database": types.StringType,
		},
	}

	var roleValues []attr.Value
	for _, role := range roles {
		roleValues = append(roleValues, types.ObjectValueMust(
			roleType.AttrTypes,
			map[string]attr.Value{
				"role":     types.StringValue(role.Role),
				"database": types.StringValue(role.Database),
			},
		))
	}

	set, diags := types.SetValue(roleType, roleValues)
	if diags.HasError() {
		return types.SetNull(roleType), fmt.Errorf("error creating set: %v", diags)
	}
	return set, nil
}
