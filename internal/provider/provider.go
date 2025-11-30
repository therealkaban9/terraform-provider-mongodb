// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/hashicorp/terraform-provider-mongodb/internal/client"
)

// Ensure MongoDBProvider satisfies various provider interfaces
var _ provider.Provider = &MongoDBProvider{}
var _ provider.ProviderWithFunctions = &MongoDBProvider{}

// MongoDBProvider defines the provider implementation
type MongoDBProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// MongoDBProviderModel describes the provider data model
type MongoDBProviderModel struct {
	ConnectionString types.String `tfsdk:"connection_string"`
	Database         types.String `tfsdk:"database"`
	Timeout          types.Int64  `tfsdk:"timeout"`
	MaxRetries       types.Int64  `tfsdk:"max_retries"`
}

func (p *MongoDBProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "mongodb"
	resp.Version = p.version
}

func (p *MongoDBProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing MongoDB resources including databases, users, and roles.",
		Attributes: map[string]schema.Attribute{
			"connection_string": schema.StringAttribute{
				Description: "MongoDB connection string (e.g., mongodb://localhost:27017). Can also be set via MONGODB_CONNECTION_STRING environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"database": schema.StringAttribute{
				Description: "Default database to use for authentication. Can also be set via MONGODB_DATABASE environment variable.",
				Optional:    true,
			},
			"timeout": schema.Int64Attribute{
				Description: "Connection timeout in seconds. Defaults to 10 seconds.",
				Optional:    true,
			},
			"max_retries": schema.Int64Attribute{
				Description: "Maximum number of retries for transient errors. Defaults to 3.",
				Optional:    true,
			},
		},
	}
}

func (p *MongoDBProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring MongoDB provider")

	var config MongoDBProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get connection string from config or environment
	connectionString := config.ConnectionString.ValueString()
	if connectionString == "" {
		connectionString = os.Getenv("MONGODB_CONNECTION_STRING")
	}

	if connectionString == "" {
		resp.Diagnostics.AddError(
			"Missing MongoDB Connection String",
			"The provider cannot create the MongoDB client as there is a missing or empty value for the MongoDB connection string. "+
				"Set the connection_string value in the configuration or use the MONGODB_CONNECTION_STRING environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
		return
	}

	// Get database from config or environment
	database := config.Database.ValueString()
	if database == "" {
		database = os.Getenv("MONGODB_DATABASE")
	}

	// Get timeout
	timeout := time.Duration(10) * time.Second
	if !config.Timeout.IsNull() {
		timeout = time.Duration(config.Timeout.ValueInt64()) * time.Second
	}

	// Get max retries
	maxRetries := 3
	if !config.MaxRetries.IsNull() {
		maxRetries = int(config.MaxRetries.ValueInt64())
	}

	tflog.Debug(ctx, "Creating MongoDB client", map[string]any{
		"timeout":     timeout,
		"max_retries": maxRetries,
	})

	// Create MongoDB client
	cfg := &client.Config{
		ConnectionString: connectionString,
		ConnectTimeout:   timeout,
		MaxRetries:       maxRetries,
	}

	mongoClient, err := client.New(ctx, cfg)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create MongoDB Client",
			"An unexpected error occurred when creating the MongoDB client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"MongoDB Client Error: "+err.Error(),
		)
		return
	}

	// Test connection
	if err := mongoClient.Ping(ctx); err != nil {
		resp.Diagnostics.AddError(
			"Unable to Connect to MongoDB",
			"An error occurred while attempting to connect to MongoDB. "+
				"Please verify your connection string and network connectivity.\n\n"+
				"MongoDB Error: "+err.Error(),
		)
		return
	}

	tflog.Info(ctx, "MongoDB provider configured successfully")

	// Make the MongoDB client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = mongoClient
	resp.ResourceData = mongoClient
}

func (p *MongoDBProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewDatabaseResource,
		NewUserResource,
		NewRoleResource,
	}
}

func (p *MongoDBProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}

func (p *MongoDBProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &MongoDBProvider{
			version: version,
		}
	}
}
