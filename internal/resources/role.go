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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/hashicorp/terraform-provider-mongodb/internal/client"
)

var _ resource.Resource = &RoleResource{}
var _ resource.ResourceWithImportState = &RoleResource{}

func NewRoleResource() resource.Resource {
	return &RoleResource{}
}

type RoleResource struct {
	client client.MongoDBClient
}

type RoleResourceModel struct {
	ID             types.String `tfsdk:"id"`
	RoleName       types.String `tfsdk:"role_name"`
	Database       types.String `tfsdk:"database"`
	Privileges     types.Set    `tfsdk:"privileges"`
	InheritedRoles types.Set    `tfsdk:"inherited_roles"`
}

type PrivilegeModel struct {
	Resource types.Object `tfsdk:"resource"`
	Actions  types.Set    `tfsdk:"actions"`
}

type ResourceModel struct {
	Database   types.String `tfsdk:"database"`
	Collection types.String `tfsdk:"collection"`
	Cluster    types.Bool   `tfsdk:"cluster"`
}

type RoleRefModel struct {
	Role     types.String `tfsdk:"role"`
	Database types.String `tfsdk:"database"`
}

func (r *RoleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (r *RoleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a MongoDB custom role with privileges and inherited roles.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Role identifier in format database/roleName.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"role_name": schema.StringAttribute{
				Description: "Name of the role.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"database": schema.StringAttribute{
				Description: "Database where the role is defined.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"privileges": schema.SetNestedBlock{
				Description: "List of privileges for this role.",
				NestedObject: schema.NestedBlockObject{
					Blocks: map[string]schema.Block{
						"resource": schema.SingleNestedBlock{
							Description: "Resource to which the privilege applies.",
							Attributes: map[string]schema.Attribute{
								"database": schema.StringAttribute{
									Description: "Database name (empty for all databases).",
									Optional:    true,
								},
								"collection": schema.StringAttribute{
									Description: "Collection name (empty for all collections).",
									Optional:    true,
								},
								"cluster": schema.BoolAttribute{
									Description: "Whether this privilege applies to the cluster.",
									Optional:    true,
									Computed:    true,
									Default:     booldefault.StaticBool(false),
								},
							},
						},
					},
					Attributes: map[string]schema.Attribute{
						"actions": schema.SetAttribute{
							Description: "Actions allowed on the resource (e.g., find, insert, update).",
							Required:    true,
							ElementType: types.StringType,
						},
					},
				},
			},
			"inherited_roles": schema.SetNestedBlock{
				Description: "Roles from which this role inherits privileges.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"role": schema.StringAttribute{
							Description: "Name of the inherited role.",
							Required:    true,
						},
						"database": schema.StringAttribute{
							Description: "Database where the inherited role is defined.",
							Required:    true,
						},
					},
				},
			},
		},
	}
}

func (r *RoleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *RoleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data RoleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating role", map[string]any{
		"role_name": data.RoleName.ValueString(),
		"database":  data.Database.ValueString(),
	})

	// Convert privileges and inherited roles
	privileges, err := r.convertPrivilegesFromModel(ctx, data.Privileges)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Privileges", err.Error())
		return
	}

	inheritedRoles, err := r.convertInheritedRolesFromModel(ctx, data.InheritedRoles)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Inherited Roles", err.Error())
		return
	}

	// Create role
	err = r.client.CreateRole(
		ctx,
		data.Database.ValueString(),
		data.RoleName.ValueString(),
		privileges,
		inheritedRoles,
	)

	if err != nil {
		if client.IsDuplicateKeyError(err) {
			resp.Diagnostics.AddError(
				"Role Already Exists",
				fmt.Sprintf("Role %s already exists in database %s.", data.RoleName.ValueString(), data.Database.ValueString()),
			)
		} else {
			resp.Diagnostics.AddError("Error Creating Role", err.Error())
		}
		return
	}

	// Set ID
	data.ID = types.StringValue(fmt.Sprintf("%s/%s", data.Database.ValueString(), data.RoleName.ValueString()))

	tflog.Trace(ctx, "Created role resource")

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RoleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data RoleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading role", map[string]any{
		"role_name": data.RoleName.ValueString(),
		"database":  data.Database.ValueString(),
	})

	// Get role
	role, err := r.client.GetRole(ctx, data.Database.ValueString(), data.RoleName.ValueString())
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Role", err.Error())
		return
	}

	// Update state
	data.ID = types.StringValue(fmt.Sprintf("%s/%s", role.Database, role.Name))
	data.RoleName = types.StringValue(role.Name)
	data.Database = types.StringValue(role.Database)

	// Convert privileges and inherited roles to model
	privilegesSet, err := r.convertPrivilegesToModel(ctx, role.Privileges)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Privileges", err.Error())
		return
	}
	data.Privileges = privilegesSet

	inheritedRolesSet, err := r.convertInheritedRolesToModel(ctx, role.InheritedRoles)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Inherited Roles", err.Error())
		return
	}
	data.InheritedRoles = inheritedRolesSet

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RoleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data RoleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating role", map[string]any{
		"role_name": data.RoleName.ValueString(),
		"database":  data.Database.ValueString(),
	})

	// Convert privileges and inherited roles
	privileges, err := r.convertPrivilegesFromModel(ctx, data.Privileges)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Privileges", err.Error())
		return
	}

	inheritedRoles, err := r.convertInheritedRolesFromModel(ctx, data.InheritedRoles)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Inherited Roles", err.Error())
		return
	}

	// Update role
	err = r.client.UpdateRole(
		ctx,
		data.Database.ValueString(),
		data.RoleName.ValueString(),
		privileges,
		inheritedRoles,
	)

	if err != nil {
		resp.Diagnostics.AddError("Error Updating Role", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RoleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data RoleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting role", map[string]any{
		"role_name": data.RoleName.ValueString(),
		"database":  data.Database.ValueString(),
	})

	// Delete role
	err := r.client.DeleteRole(ctx, data.Database.ValueString(), data.RoleName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Deleting Role", err.Error())
		return
	}
}

func (r *RoleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: database/roleName
	idParts := strings.Split(req.ID, "/")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Expected import ID in format 'database/roleName', got: %s", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("database"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("role_name"), idParts[1])...)
}

// Helper functions

func (r *RoleResource) convertPrivilegesFromModel(ctx context.Context, privilegesSet types.Set) ([]client.Privilege, error) {
	if privilegesSet.IsNull() || privilegesSet.IsUnknown() {
		return []client.Privilege{}, nil
	}

	var privilegesModels []PrivilegeModel
	diags := privilegesSet.ElementsAs(ctx, &privilegesModels, false)
	if diags.HasError() {
		return nil, fmt.Errorf("error converting privileges: %v", diags)
	}

	privileges := make([]client.Privilege, len(privilegesModels))
	for i, pm := range privilegesModels {
		var resourceModel ResourceModel
		diags := pm.Resource.As(ctx, &resourceModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return nil, fmt.Errorf("error converting resource: %v", diags)
		}

		var actions []string
		diags = pm.Actions.ElementsAs(ctx, &actions, false)
		if diags.HasError() {
			return nil, fmt.Errorf("error converting actions: %v", diags)
		}

		privileges[i] = client.Privilege{
			Resource: client.Resource{
				Database:   resourceModel.Database.ValueString(),
				Collection: resourceModel.Collection.ValueString(),
				Cluster:    resourceModel.Cluster.ValueBool(),
			},
			Actions: actions,
		}
	}

	return privileges, nil
}

func (r *RoleResource) convertPrivilegesToModel(ctx context.Context, privileges []client.Privilege) (types.Set, error) {
	resourceType := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"database":   types.StringType,
			"collection": types.StringType,
			"cluster":    types.BoolType,
		},
	}

	privilegeType := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"resource": resourceType,
			"actions":  types.SetType{ElemType: types.StringType},
		},
	}

	var privilegeValues []attr.Value
	for _, priv := range privileges {
		actionValues := make([]attr.Value, len(priv.Actions))
		for i, action := range priv.Actions {
			actionValues[i] = types.StringValue(action)
		}

		actionsSet, _ := types.SetValue(types.StringType, actionValues)

		resourceObj := types.ObjectValueMust(
			resourceType.AttrTypes,
			map[string]attr.Value{
				"database":   types.StringValue(priv.Resource.Database),
				"collection": types.StringValue(priv.Resource.Collection),
				"cluster":    types.BoolValue(priv.Resource.Cluster),
			},
		)

		privilegeValues = append(privilegeValues, types.ObjectValueMust(
			privilegeType.AttrTypes,
			map[string]attr.Value{
				"resource": resourceObj,
				"actions":  actionsSet,
			},
		))
	}

	set, diags := types.SetValue(privilegeType, privilegeValues)
	if diags.HasError() {
		return types.SetNull(privilegeType), fmt.Errorf("error creating set: %v", diags)
	}
	return set, nil
}

func (r *RoleResource) convertInheritedRolesFromModel(ctx context.Context, rolesSet types.Set) ([]client.RoleRef, error) {
	if rolesSet.IsNull() || rolesSet.IsUnknown() {
		return []client.RoleRef{}, nil
	}

	var rolesModels []RoleRefModel
	diags := rolesSet.ElementsAs(ctx, &rolesModels, false)
	if diags.HasError() {
		return nil, fmt.Errorf("error converting inherited roles: %v", diags)
	}

	roles := make([]client.RoleRef, len(rolesModels))
	for i, rm := range rolesModels {
		roles[i] = client.RoleRef{
			Role:     rm.Role.ValueString(),
			Database: rm.Database.ValueString(),
		}
	}

	return roles, nil
}

func (r *RoleResource) convertInheritedRolesToModel(ctx context.Context, roles []client.RoleRef) (types.Set, error) {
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
