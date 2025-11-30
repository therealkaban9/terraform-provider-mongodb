// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"sort"
	"time"

	"github.com/cenkalti/backoff/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDBClient interface for MongoDB operations
type MongoDBClient interface {
	// Database operations
	CreateDatabase(ctx context.Context, name string, collation *Collation) error
	DeleteDatabase(ctx context.Context, name string) error
	GetDatabase(ctx context.Context, name string) (*Database, error)
	ListDatabases(ctx context.Context) ([]Database, error)

	// User operations
	CreateUser(ctx context.Context, database, username, password string, roles []UserRole) error
	UpdateUser(ctx context.Context, database, username string, password *string, roles []UserRole) error
	DeleteUser(ctx context.Context, database, username string) error
	GetUser(ctx context.Context, database, username string) (*User, error)

	// Role operations
	CreateRole(ctx context.Context, database, roleName string, privileges []Privilege, inheritedRoles []RoleRef) error
	UpdateRole(ctx context.Context, database, roleName string, privileges []Privilege, inheritedRoles []RoleRef) error
	DeleteRole(ctx context.Context, database, roleName string) error
	GetRole(ctx context.Context, database, roleName string) (*Role, error)

	// Connection management
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
}

// Collation represents MongoDB collation settings
type Collation struct {
	Locale          string
	CaseLevel       bool
	CaseFirst       string
	Strength        int
	NumericOrdering bool
	Alternate       string
	MaxVariable     string
	Backwards       bool
}

// Database represents a MongoDB database
type Database struct {
	Name      string
	SizeOnDisk int64
	Empty     bool
	Collation *Collation
}

// UserRole represents a role assigned to a user
type UserRole struct {
	Role     string
	Database string
}

// User represents a MongoDB user
type User struct {
	Username string
	Database string
	Roles    []UserRole
}

// Privilege represents a privilege for a role
type Privilege struct {
	Resource Resource
	Actions  []string
}

// Resource represents a resource for privileges
type Resource struct {
	Database   string
	Collection string
	Cluster    bool
}

// RoleRef represents a reference to a role
type RoleRef struct {
	Role     string
	Database string
}

// Role represents a MongoDB role
type Role struct {
	Name           string
	Database       string
	Privileges     []Privilege
	InheritedRoles []RoleRef
}

// Config holds configuration for MongoDB client
type Config struct {
	ConnectionString string
	ConnectTimeout   time.Duration
	MaxRetries       int
}

// client implements MongoDBClient interface
type client struct {
	mongoClient *mongo.Client
	config      *Config
}

// New creates a new MongoDB client
func New(ctx context.Context, cfg *Config) (MongoDBClient, error) {
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 10 * time.Second
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}

	clientOptions := options.Client().
		ApplyURI(cfg.ConnectionString).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(cfg.ConnectTimeout)

	mongoClient, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, WrapError("connect to MongoDB", err)
	}

	// Verify connection with retry
	err = withRetry(ctx, cfg.MaxRetries, func() error {
		return mongoClient.Ping(ctx, nil)
	})
	if err != nil {
		return nil, WrapError("ping MongoDB", err)
	}

	return &client{
		mongoClient: mongoClient,
		config:      cfg,
	}, nil
}

// Ping verifies connection to MongoDB
func (c *client) Ping(ctx context.Context) error {
	return c.mongoClient.Ping(ctx, nil)
}

// Close closes the MongoDB connection
func (c *client) Close(ctx context.Context) error {
	if c.mongoClient != nil {
		return c.mongoClient.Disconnect(ctx)
	}
	return nil
}

// CreateDatabase creates a new database
func (c *client) CreateDatabase(ctx context.Context, name string, collation *Collation) error {
	// MongoDB creates databases implicitly, so we create a dummy collection to ensure it exists
	db := c.mongoClient.Database(name)

	collOpts := &options.CreateCollectionOptions{}
	if collation != nil {
		collOpts.Collation = toMongoCollation(collation)
	}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return db.CreateCollection(ctx, "_terraform_init", collOpts)
	})

	if err != nil {
		if IsDuplicateKeyError(err) {
			return ErrDatabaseExists
		}
		return WrapError("create database", err)
	}

	return nil
}

// DeleteDatabase deletes a database
func (c *client) DeleteDatabase(ctx context.Context, name string) error {
	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(name).Drop(ctx)
	})

	if err != nil {
		return WrapError("delete database", err)
	}
	return nil
}

// GetDatabase retrieves database information
func (c *client) GetDatabase(ctx context.Context, name string) (*Database, error) {
	var result struct {
		Databases []struct {
			Name       string `bson:"name"`
			SizeOnDisk int64  `bson:"sizeOnDisk"`
			Empty      bool   `bson:"empty"`
		} `bson:"databases"`
	}

	cmd := bson.D{{Key: "listDatabases", Value: 1}, {Key: "filter", Value: bson.D{{Key: "name", Value: name}}}}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database("admin").RunCommand(ctx, cmd).Decode(&result)
	})

	if err != nil {
		return nil, WrapError("get database", err)
	}

	if len(result.Databases) == 0 {
		return nil, ErrDatabaseNotFound
	}

	db := &Database{
		Name:      result.Databases[0].Name,
		SizeOnDisk: result.Databases[0].SizeOnDisk,
		Empty:     result.Databases[0].Empty,
	}

	return db, nil
}

// ListDatabases lists all databases
func (c *client) ListDatabases(ctx context.Context) ([]Database, error) {
	var result struct {
		Databases []struct {
			Name       string `bson:"name"`
			SizeOnDisk int64  `bson:"sizeOnDisk"`
			Empty      bool   `bson:"empty"`
		} `bson:"databases"`
	}

	cmd := bson.D{{Key: "listDatabases", Value: 1}}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database("admin").RunCommand(ctx, cmd).Decode(&result)
	})

	if err != nil {
		return nil, WrapError("list databases", err)
	}

	databases := make([]Database, len(result.Databases))
	for i, db := range result.Databases {
		databases[i] = Database{
			Name:      db.Name,
			SizeOnDisk: db.SizeOnDisk,
			Empty:     db.Empty,
		}
	}

	return databases, nil
}

// CreateUser creates a new user
func (c *client) CreateUser(ctx context.Context, database, username, password string, roles []UserRole) error {
	mongoRoles := make([]bson.D, len(roles))
	for i, role := range roles {
		mongoRoles[i] = bson.D{
			{Key: "role", Value: role.Role},
			{Key: "db", Value: role.Database},
		}
	}

	cmd := bson.D{
		{Key: "createUser", Value: username},
		{Key: "pwd", Value: password},
		{Key: "roles", Value: mongoRoles},
	}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Err()
	})

	if err != nil {
		if IsDuplicateKeyError(err) {
			return ErrUserExists
		}
		return WrapError("create user", err)
	}

	return nil
}

// UpdateUser updates an existing user
func (c *client) UpdateUser(ctx context.Context, database, username string, password *string, roles []UserRole) error {
	updateDoc := bson.D{}

	if password != nil {
		updateDoc = append(updateDoc, bson.E{Key: "pwd", Value: *password})
	}

	if roles != nil {
		mongoRoles := make([]bson.D, len(roles))
		for i, role := range roles {
			mongoRoles[i] = bson.D{
				{Key: "role", Value: role.Role},
				{Key: "db", Value: role.Database},
			}
		}
		updateDoc = append(updateDoc, bson.E{Key: "roles", Value: mongoRoles})
	}

	if len(updateDoc) == 0 {
		return nil // Nothing to update
	}

	cmd := bson.D{{Key: "updateUser", Value: username}}
	cmd = append(cmd, updateDoc...)

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Err()
	})

	if err != nil {
		if IsNotFoundError(err) {
			return ErrUserNotFound
		}
		return WrapError("update user", err)
	}

	return nil
}

// DeleteUser deletes a user
func (c *client) DeleteUser(ctx context.Context, database, username string) error {
	cmd := bson.D{{Key: "dropUser", Value: username}}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Err()
	})

	if err != nil {
		return WrapError("delete user", err)
	}

	return nil
}

// GetUser retrieves user information
func (c *client) GetUser(ctx context.Context, database, username string) (*User, error) {
	var result struct {
		Users []struct {
			User  string `bson:"user"`
			DB    string `bson:"db"`
			Roles []struct {
				Role string `bson:"role"`
				DB   string `bson:"db"`
			} `bson:"roles"`
		} `bson:"users"`
	}

	cmd := bson.D{{Key: "usersInfo", Value: bson.D{{Key: "user", Value: username}, {Key: "db", Value: database}}}}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Decode(&result)
	})

	if err != nil {
		return nil, WrapError("get user", err)
	}

	if len(result.Users) == 0 {
		return nil, ErrUserNotFound
	}

	userRoles := make([]UserRole, len(result.Users[0].Roles))
	for i, role := range result.Users[0].Roles {
		userRoles[i] = UserRole{
			Role:     role.Role,
			Database: role.DB,
		}
	}

	user := &User{
		Username: result.Users[0].User,
		Database: result.Users[0].DB,
		Roles:    userRoles,
	}

	return user, nil
}

// CreateRole creates a new role
func (c *client) CreateRole(ctx context.Context, database, roleName string, privileges []Privilege, inheritedRoles []RoleRef) error {
	mongoPrivileges := make([]bson.D, len(privileges))
	for i, priv := range privileges {
		resource := bson.D{}
		if priv.Resource.Cluster {
			resource = bson.D{{Key: "cluster", Value: true}}
		} else {
			// MongoDB requires either both db and collection, or neither
			if priv.Resource.Database != "" || priv.Resource.Collection != "" {
				resource = bson.D{
					{Key: "db", Value: priv.Resource.Database},
					{Key: "collection", Value: priv.Resource.Collection},
				}
			}
		}

		mongoPrivileges[i] = bson.D{
			{Key: "resource", Value: resource},
			{Key: "actions", Value: priv.Actions},
		}
	}

	mongoRoles := make([]bson.D, len(inheritedRoles))
	for i, role := range inheritedRoles {
		mongoRoles[i] = bson.D{
			{Key: "role", Value: role.Role},
			{Key: "db", Value: role.Database},
		}
	}

	cmd := bson.D{
		{Key: "createRole", Value: roleName},
		{Key: "privileges", Value: mongoPrivileges},
		{Key: "roles", Value: mongoRoles},
	}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Err()
	})

	if err != nil {
		if IsDuplicateKeyError(err) {
			return ErrRoleExists
		}
		return WrapError("create role", err)
	}

	return nil
}

// UpdateRole updates an existing role
func (c *client) UpdateRole(ctx context.Context, database, roleName string, privileges []Privilege, inheritedRoles []RoleRef) error {
	mongoPrivileges := make([]bson.D, len(privileges))
	for i, priv := range privileges {
		resource := bson.D{}
		if priv.Resource.Cluster {
			resource = bson.D{{Key: "cluster", Value: true}}
		} else {
			// MongoDB requires either both db and collection, or neither
			if priv.Resource.Database != "" || priv.Resource.Collection != "" {
				resource = bson.D{
					{Key: "db", Value: priv.Resource.Database},
					{Key: "collection", Value: priv.Resource.Collection},
				}
			}
		}

		mongoPrivileges[i] = bson.D{
			{Key: "resource", Value: resource},
			{Key: "actions", Value: priv.Actions},
		}
	}

	mongoRoles := make([]bson.D, len(inheritedRoles))
	for i, role := range inheritedRoles {
		mongoRoles[i] = bson.D{
			{Key: "role", Value: role.Role},
			{Key: "db", Value: role.Database},
		}
	}

	cmd := bson.D{
		{Key: "updateRole", Value: roleName},
		{Key: "privileges", Value: mongoPrivileges},
		{Key: "roles", Value: mongoRoles},
	}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Err()
	})

	if err != nil {
		if IsNotFoundError(err) {
			return ErrRoleNotFound
		}
		return WrapError("update role", err)
	}

	return nil
}

// DeleteRole deletes a role
func (c *client) DeleteRole(ctx context.Context, database, roleName string) error {
	cmd := bson.D{{Key: "dropRole", Value: roleName}}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Err()
	})

	if err != nil {
		return WrapError("delete role", err)
	}

	return nil
}

// GetRole retrieves role information
func (c *client) GetRole(ctx context.Context, database, roleName string) (*Role, error) {
	var result struct {
		Roles []struct {
			Role       string `bson:"role"`
			DB         string `bson:"db"`
			Privileges []struct {
				Resource struct {
					DB         string `bson:"db"`
					Collection string `bson:"collection"`
					Cluster    bool   `bson:"cluster"`
				} `bson:"resource"`
				Actions []string `bson:"actions"`
			} `bson:"privileges"`
			Roles []struct {
				Role string `bson:"role"`
				DB   string `bson:"db"`
			} `bson:"roles"`
		} `bson:"roles"`
	}

	cmd := bson.D{
		{Key: "rolesInfo", Value: bson.D{{Key: "role", Value: roleName}, {Key: "db", Value: database}}},
		{Key: "showPrivileges", Value: true},
	}

	err := withRetry(ctx, c.config.MaxRetries, func() error {
		return c.mongoClient.Database(database).RunCommand(ctx, cmd).Decode(&result)
	})

	if err != nil {
		return nil, WrapError("get role", err)
	}

	if len(result.Roles) == 0 {
		return nil, ErrRoleNotFound
	}

	privileges := make([]Privilege, len(result.Roles[0].Privileges))
	for i, priv := range result.Roles[0].Privileges {
		// Sort actions for consistent ordering
		actions := make([]string, len(priv.Actions))
		copy(actions, priv.Actions)
		sort.Strings(actions)

		privileges[i] = Privilege{
			Resource: Resource{
				Database:   priv.Resource.DB,
				Collection: priv.Resource.Collection,
				Cluster:    priv.Resource.Cluster,
			},
			Actions: actions,
		}
	}

	roles := make([]RoleRef, len(result.Roles[0].Roles))
	for i, role := range result.Roles[0].Roles {
		roles[i] = RoleRef{
			Role:     role.Role,
			Database: role.DB,
		}
	}

	roleObj := &Role{
		Name:           result.Roles[0].Role,
		Database:       result.Roles[0].DB,
		Privileges:     privileges,
		InheritedRoles: roles,
	}

	return roleObj, nil
}

// withRetry executes function with exponential backoff retry
func withRetry(ctx context.Context, maxRetries int, fn func() error) error {
	bo := backoff.NewExponentialBackOff()
	bo.MaxElapsedTime = time.Duration(maxRetries) * time.Second

	return backoff.Retry(func() error {
		err := fn()
		if err == nil {
			return nil
		}

		// Don't retry on certain errors
		if IsAuthError(err) || IsDuplicateKeyError(err) {
			return backoff.Permanent(err)
		}

		return err
	}, backoff.WithContext(bo, ctx))
}

// toMongoCollation converts Collation to mongo.Collation
func toMongoCollation(c *Collation) *options.Collation {
	if c == nil {
		return nil
	}

	return &options.Collation{
		Locale:          c.Locale,
		CaseLevel:       c.CaseLevel,
		CaseFirst:       c.CaseFirst,
		Strength:        c.Strength,
		NumericOrdering: c.NumericOrdering,
		Alternate:       c.Alternate,
		MaxVariable:     c.MaxVariable,
		Backwards:       c.Backwards,
	}
}
