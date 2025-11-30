// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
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
	Host             types.String `tfsdk:"host"`
	Port             types.Int64  `tfsdk:"port"`
	Username         types.String `tfsdk:"username"`
	Password         types.String `tfsdk:"password"`
	AuthDatabase     types.String `tfsdk:"auth_database"`
	UseTLS           types.Bool   `tfsdk:"use_tls"`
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
				Description: "MongoDB connection string (e.g., mongodb://localhost:27017 or mongodb+srv://cluster.mongodb.net). " +
					"Can also be set via MONGODB_CONNECTION_STRING environment variable. " +
					"Mutually exclusive with host/port configuration.",
				Optional:  true,
				Sensitive: true,
			},
			"host": schema.StringAttribute{
				Description: "MongoDB server hostname or IP address (e.g., localhost or cluster.mongodb.net). " +
					"Can also be set via MONGODB_HOST environment variable. " +
					"Used when connection_string is not provided.",
				Optional: true,
			},
			"port": schema.Int64Attribute{
				Description: "MongoDB server port. Defaults to 27017. Can also be set via MONGODB_PORT environment variable.",
				Optional:    true,
			},
			"username": schema.StringAttribute{
				Description: "Username for MongoDB authentication. Can also be set via MONGODB_USERNAME environment variable.",
				Optional:    true,
			},
			"password": schema.StringAttribute{
				Description: "Password for MongoDB authentication. Can also be set via MONGODB_PASSWORD environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"auth_database": schema.StringAttribute{
				Description: "Database to use for authentication. Defaults to 'admin'. Can also be set via MONGODB_AUTH_DATABASE environment variable.",
				Optional:    true,
			},
			"use_tls": schema.BoolAttribute{
				Description: "Enable TLS/SSL connection. Defaults to false. Can also be set via MONGODB_USE_TLS environment variable.",
				Optional:    true,
			},
			"database": schema.StringAttribute{
				Description: "Default database (deprecated, use auth_database instead). Can also be set via MONGODB_DATABASE environment variable.",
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

	// Get individual connection parameters
	host := config.Host.ValueString()
	if host == "" {
		host = os.Getenv("MONGODB_HOST")
	}

	port := int64(27017)
	if !config.Port.IsNull() {
		port = config.Port.ValueInt64()
	} else if portEnv := os.Getenv("MONGODB_PORT"); portEnv != "" {
		if p, err := strconv.ParseInt(portEnv, 10, 64); err == nil {
			port = p
		}
	}

	username := config.Username.ValueString()
	if username == "" {
		username = os.Getenv("MONGODB_USERNAME")
	}

	password := config.Password.ValueString()
	if password == "" {
		password = os.Getenv("MONGODB_PASSWORD")
	}

	authDatabase := config.AuthDatabase.ValueString()
	if authDatabase == "" {
		authDatabase = os.Getenv("MONGODB_AUTH_DATABASE")
	}
	if authDatabase == "" {
		// Fallback to deprecated database field
		authDatabase = config.Database.ValueString()
		if authDatabase == "" {
			authDatabase = os.Getenv("MONGODB_DATABASE")
		}
	}
	if authDatabase == "" {
		authDatabase = "admin"
	}

	useTLS := false
	if !config.UseTLS.IsNull() {
		useTLS = config.UseTLS.ValueBool()
	} else if tlsEnv := os.Getenv("MONGODB_USE_TLS"); tlsEnv == "true" || tlsEnv == "1" {
		useTLS = true
	}

	// Build connection string if not provided
	if connectionString == "" {
		if host == "" {
			resp.Diagnostics.AddError(
				"Missing MongoDB Configuration",
				"The provider requires either a connection_string or host to be configured. "+
					"Set the connection_string or host value in the configuration, or use the "+
					"MONGODB_CONNECTION_STRING or MONGODB_HOST environment variables.",
			)
			return
		}

		// Build connection string from parts
		protocol := "mongodb"
		if useTLS {
			protocol = "mongodb+srv"
		}

		if username != "" && password != "" {
			connectionString = fmt.Sprintf("%s://%s:%s@%s:%d/?authSource=%s",
				protocol, username, password, host, port, authDatabase)
		} else {
			connectionString = fmt.Sprintf("%s://%s:%d", protocol, host, port)
		}

		tflog.Debug(ctx, "Built connection string from individual parameters", map[string]any{
			"host":          host,
			"port":          port,
			"authDatabase":  authDatabase,
			"useTLS":        useTLS,
			"hasCredentials": username != "" && password != "",
		})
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

	// Create MongoDB client
	mongoClient, err := client.New(ctx, &client.Config{
		ConnectionString: connectionString,
		ConnectTimeout:   timeout,
		MaxRetries:       maxRetries,
	})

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
			"The provider was unable to establish a connection to MongoDB. "+
				"Please verify your connection settings.\n\n"+
				"MongoDB Connection Error: "+err.Error(),
		)
		return
	}

	resp.DataSourceData = mongoClient
	resp.ResourceData = mongoClient

	tflog.Info(ctx, "Configured MongoDB provider", map[string]any{
		"timeout":    timeout.Seconds(),
		"maxRetries": maxRetries,
	})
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
