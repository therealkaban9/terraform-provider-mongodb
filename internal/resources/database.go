// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/hashicorp/terraform-provider-mongodb/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &DatabaseResource{}
var _ resource.ResourceWithImportState = &DatabaseResource{}

func NewDatabaseResource() resource.Resource {
	return &DatabaseResource{}
}

// DatabaseResource defines the resource implementation
type DatabaseResource struct {
	client client.MongoDBClient
}

// DatabaseResourceModel describes the resource data model
type DatabaseResourceModel struct {
	ID        types.String       `tfsdk:"id"`
	Name      types.String       `tfsdk:"name"`
	Collation *CollationModel    `tfsdk:"collation"`
}

// CollationModel describes the collation data model
type CollationModel struct {
	Locale          types.String `tfsdk:"locale"`
	CaseLevel       types.Bool   `tfsdk:"case_level"`
	CaseFirst       types.String `tfsdk:"case_first"`
	Strength        types.Int64  `tfsdk:"strength"`
	NumericOrdering types.Bool   `tfsdk:"numeric_ordering"`
	Alternate       types.String `tfsdk:"alternate"`
	MaxVariable     types.String `tfsdk:"max_variable"`
	Backwards       types.Bool   `tfsdk:"backwards"`
}

func (r *DatabaseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *DatabaseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a MongoDB database with optional collation settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Database identifier (same as name).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the database. Must not contain spaces or special characters.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"collation": schema.SingleNestedBlock{
				Description: "Default collation settings for the database.",
				Attributes: map[string]schema.Attribute{
					"locale": schema.StringAttribute{
						Description: "The locale for the collation (e.g., 'en_US').",
						Optional:    true,
					},
					"case_level": schema.BoolAttribute{
						Description: "Whether to include case comparison.",
						Optional:    true,
					},
					"case_first": schema.StringAttribute{
						Description: "Whether uppercase or lowercase sorts first (upper, lower, or off).",
						Optional:    true,
					},
					"strength": schema.Int64Attribute{
						Description: "The level of comparison to perform (1-5).",
						Optional:    true,
						PlanModifiers: []planmodifier.Int64{
							int64planmodifier.UseStateForUnknown(),
						},
					},
					"numeric_ordering": schema.BoolAttribute{
						Description: "Whether to use numeric ordering for strings containing numbers.",
						Optional:    true,
					},
					"alternate": schema.StringAttribute{
						Description: "Whether to consider whitespace and punctuation as base characters.",
						Optional:    true,
					},
					"max_variable": schema.StringAttribute{
						Description: "Control which characters are affected by alternate setting.",
						Optional:    true,
					},
					"backwards": schema.BoolAttribute{
						Description: "Whether strings with diacritics sort from back of string.",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (r *DatabaseResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	mongoClient, ok := req.ProviderData.(client.MongoDBClient)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected client.MongoDBClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = mongoClient
}

func (r *DatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating database", map[string]any{"name": data.Name.ValueString()})

	// Convert collation model to client collation
	var collation *client.Collation
	if data.Collation != nil {
		collation = &client.Collation{
			Locale:          data.Collation.Locale.ValueString(),
			CaseLevel:       data.Collation.CaseLevel.ValueBool(),
			CaseFirst:       data.Collation.CaseFirst.ValueString(),
			Strength:        int(data.Collation.Strength.ValueInt64()),
			NumericOrdering: data.Collation.NumericOrdering.ValueBool(),
			Alternate:       data.Collation.Alternate.ValueString(),
			MaxVariable:     data.Collation.MaxVariable.ValueString(),
			Backwards:       data.Collation.Backwards.ValueBool(),
		}
	}

	// Create database
	err := r.client.CreateDatabase(ctx, data.Name.ValueString(), collation)
	if err != nil {
		if client.IsDuplicateKeyError(err) {
			resp.Diagnostics.AddError(
				"Database Already Exists",
				fmt.Sprintf("Database %s already exists. If you want to manage this database with Terraform, import it first.", data.Name.ValueString()),
			)
		} else {
			resp.Diagnostics.AddError(
				"Error Creating Database",
				"Could not create database: "+err.Error(),
			)
		}
		return
	}

	// Set ID to database name
	data.ID = data.Name

	tflog.Trace(ctx, "Created database resource")

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading database", map[string]any{"name": data.Name.ValueString()})

	// Get database information
	db, err := r.client.GetDatabase(ctx, data.Name.ValueString())
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error Reading Database",
			"Could not read database: "+err.Error(),
		)
		return
	}

	// Update data model
	data.ID = types.StringValue(db.Name)
	data.Name = types.StringValue(db.Name)

	if db.Collation != nil {
		data.Collation = &CollationModel{
			Locale:          types.StringValue(db.Collation.Locale),
			CaseLevel:       types.BoolValue(db.Collation.CaseLevel),
			CaseFirst:       types.StringValue(db.Collation.CaseFirst),
			Strength:        types.Int64Value(int64(db.Collation.Strength)),
			NumericOrdering: types.BoolValue(db.Collation.NumericOrdering),
			Alternate:       types.StringValue(db.Collation.Alternate),
			MaxVariable:     types.StringValue(db.Collation.MaxVariable),
			Backwards:       types.BoolValue(db.Collation.Backwards),
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatabaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data DatabaseResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Database name cannot be updated (requires replace)
	// Collation cannot be changed after database creation in MongoDB
	// So this is essentially a no-op, but we keep it for completeness

	tflog.Debug(ctx, "Updating database (no-op)", map[string]any{"name": data.Name.ValueString()})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatabaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DatabaseResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting database", map[string]any{"name": data.Name.ValueString()})

	// Delete database
	err := r.client.DeleteDatabase(ctx, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Deleting Database",
			"Could not delete database: "+err.Error(),
		)
		return
	}
}

func (r *DatabaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}
