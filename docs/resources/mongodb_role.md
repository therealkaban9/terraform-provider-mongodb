---
page_title: "mongodb_role Resource"
description: |-
  Manages a MongoDB custom role with granular privileges and role inheritance.
subcategory: "Compute"
---

# mongodb_role

Manages a MongoDB custom role with fine-grained privileges and role inheritance. Custom roles allow you to define specific permissions for your application's needs beyond the built-in roles.

## Example Usage

### Basic Custom Role

```terraform
resource "mongodb_role" "app_writer" {
  role_name = "applicationWriter"
  database  = "production"

  privileges {
    resource {
      database   = "production"
      collection = "users"
    }
    actions = ["find", "insert", "update"]
  }
}
```

### Role with Multiple Privileges

```terraform
resource "mongodb_role" "data_processor" {
  role_name = "dataProcessor"
  database  = "analytics"

  privileges {
    resource {
      database   = "analytics"
      collection = "events"
    }
    actions = ["find", "insert", "update", "remove"]
  }

  privileges {
    resource {
      database   = "analytics"
      collection = "metrics"
    }
    actions = ["find", "insert"]
  }
}
```

### Role with Inherited Roles

```terraform
resource "mongodb_role" "advanced_analyst" {
  role_name = "advancedAnalyst"
  database  = "analytics"

  privileges {
    resource {
      database   = "analytics"
      collection = "reports"
    }
    actions = ["insert", "update", "remove"]
  }

  inherited_roles {
    role     = "read"
    database = "analytics"
  }

  inherited_roles {
    role     = "read"
    database = "production"
  }
}
```

### Database-Wide Role

```terraform
resource "mongodb_role" "db_manager" {
  role_name = "databaseManager"
  database  = "application"

  privileges {
    resource {
      database   = "application"
      collection = ""  # Empty string means all collections
    }
    actions = [
      "find",
      "insert",
      "update",
      "remove",
      "createCollection",
      "dropCollection",
      "createIndex",
      "dropIndex"
    ]
  }
}
```

### Cluster-Level Role

```terraform
resource "mongodb_role" "cluster_monitor" {
  role_name = "customClusterMonitor"
  database  = "admin"

  privileges {
    resource {
      cluster = true
    }
    actions = [
      "serverStatus",
      "listDatabases",
      "dbStats",
      "connPoolStats"
    ]
  }
}
```

## Argument Reference

The following arguments are supported:

- `role_name` (Required, String) The name of the custom role. Changing this forces a new resource to be created.
  - Must be unique within the database
  - Cannot be the name of a built-in role
  - Cannot be empty

- `database` (Required, String) The database where the role is defined. Changing this forces a new resource to be created.
  - Use `admin` for cluster-level roles
  - Use application database for database-specific roles

### Privileges Block

The `privileges` block can be specified multiple times. Each block supports:

- `resource` (Required, Block) The resource to which the privilege applies. See [Resource Block](#resource-block) below.

- `actions` (Required, List of String) The actions allowed on the resource. See [Valid Actions](#valid-actions) below.

#### Resource Block

The `resource` block supports one of the following configurations:

**For Collection-Level Access:**
- `database` (Optional, String) The database name. Empty string means all databases.
- `collection` (Optional, String) The collection name. Empty string means all collections in the database.

**For Cluster-Level Access:**
- `cluster` (Optional, Boolean) Set to `true` for cluster-wide privileges.

### Inherited Roles Block

The `inherited_roles` block can be specified multiple times. Each block supports:

- `role` (Required, String) The name of the role to inherit. Can be built-in or custom.
- `database` (Required, String) The database where the role is defined.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` (String) The role identifier in format `database/role_name`.

## Valid Actions

### Query and Write Actions

- `find` - Query documents
- `insert` - Insert documents
- `remove` - Remove documents
- `update` - Update documents

### Database Management Actions

- `createCollection` - Create collections
- `dropCollection` - Drop collections
- `createIndex` - Create indexes
- `dropIndex` - Drop indexes
- `createRole` - Create roles
- `dropRole` - Drop roles
- `createUser` - Create users
- `dropUser` - Drop users
- `changePassword` - Change user passwords
- `viewRole` - View role information
- `viewUser` - View user information
- `grantRole` - Grant roles to users
- `revokeRole` - Revoke roles from users

### Diagnostic Actions

- `collStats` - Collection statistics
- `dbStats` - Database statistics
- `listCollections` - List collections
- `listIndexes` - List indexes

### Deployment Management Actions

- `serverStatus` - Server status information
- `listDatabases` - List databases
- `connPoolStats` - Connection pool statistics

See [MongoDB Privilege Actions](https://www.mongodb.com/docs/manual/reference/privilege-actions/) for a complete list.

## Import

Custom roles can be imported using the format `database/role_name`:

```bash
terraform import mongodb_role.app_writer production/applicationWriter
```

## Examples

### Read-Write with Collection Creation

```terraform
resource "mongodb_role" "app_admin" {
  role_name = "applicationAdmin"
  database  = "myapp"

  privileges {
    resource {
      database   = "myapp"
      collection = ""
    }
    actions = [
      "find",
      "insert",
      "update",
      "remove",
      "createCollection",
      "dropCollection"
    ]
  }
}
```

### Multi-Database Reader

```terraform
resource "mongodb_role" "cross_db_reader" {
  role_name = "crossDatabaseReader"
  database  = "admin"

  privileges {
    resource {
      database   = "production"
      collection = ""
    }
    actions = ["find"]
  }

  privileges {
    resource {
      database   = "staging"
      collection = ""
    }
    actions = ["find"]
  }

  privileges {
    resource {
      database   = "analytics"
      collection = ""
    }
    actions = ["find"]
  }
}
```

### Index Manager

```terraform
resource "mongodb_role" "index_manager" {
  role_name = "indexManager"
  database  = "production"

  privileges {
    resource {
      database   = "production"
      collection = ""
    }
    actions = [
      "createIndex",
      "dropIndex",
      "listIndexes"
    ]
  }

  inherited_roles {
    role     = "read"
    database = "production"
  }
}
```

### User Administrator for Specific Database

```terraform
resource "mongodb_role" "db_user_admin" {
  role_name = "databaseUserAdmin"
  database  = "application"

  privileges {
    resource {
      database   = "application"
      collection = ""
    }
    actions = [
      "createUser",
      "dropUser",
      "changePassword",
      "viewUser",
      "grantRole",
      "revokeRole"
    ]
  }
}
```

## Best Practices

### 1. Principle of Least Privilege

Grant only the minimum permissions required:

```terraform
resource "mongodb_role" "limited_writer" {
  role_name = "eventWriter"
  database  = "analytics"

  privileges {
    resource {
      database   = "analytics"
      collection = "events"  # Specific collection only
    }
    actions = ["insert"]  # Only insert, no read/update/delete
  }
}
```

### 2. Use Role Inheritance

Combine built-in roles with custom privileges:

```terraform
resource "mongodb_role" "enhanced_reader" {
  role_name = "enhancedReader"
  database  = "myapp"

  privileges {
    resource {
      database   = "myapp"
      collection = "audit_logs"
    }
    actions = ["insert"]  # Can write audit logs
  }

  inherited_roles {
    role     = "read"  # Inherits read access
    database = "myapp"
  }
}
```

### 3. Organize by Responsibility

Create roles that match your application's access patterns:

```terraform
# Role for background jobs
resource "mongodb_role" "job_processor" {
  role_name = "jobProcessor"
  database  = "jobs"

  privileges {
    resource {
      database   = "jobs"
      collection = "queue"
    }
    actions = ["find", "update", "remove"]
  }
}

# Role for API service
resource "mongodb_role" "api_service" {
  role_name = "apiService"
  database  = "api"

  privileges {
    resource {
      database   = "api"
      collection = "users"
    }
    actions = ["find", "insert", "update"]
  }
}
```

### 4. Document Role Purpose

Use descriptive names and maintain documentation:

```terraform
# Role: reportGenerator
# Purpose: Allows read access to production data and write access to reports
# Used by: Reporting microservice
resource "mongodb_role" "report_generator" {
  role_name = "reportGenerator"
  database  = "reporting"

  privileges {
    resource {
      database   = "production"
      collection = ""
    }
    actions = ["find"]
  }

  privileges {
    resource {
      database   = "reporting"
      collection = "generated_reports"
    }
    actions = ["insert", "update"]
  }
}
```

## Security Considerations

1. **Regular Audits**: Review and audit custom roles periodically
2. **Minimal Scope**: Limit privileges to specific collections when possible
3. **Avoid Wildcards**: Use specific database and collection names instead of empty strings
4. **Cluster Roles**: Be cautious with cluster-level privileges
5. **Role Naming**: Use clear, descriptive names that indicate purpose

## Troubleshooting

### Role Already Exists

Import the existing role:

```bash
terraform import mongodb_role.app_writer production/applicationWriter
```

### Invalid Action

Ensure all actions in the `actions` list are valid MongoDB privilege actions. See [Valid Actions](#valid-actions) above.

### Permission Denied

The MongoDB user used by the provider needs permission to create roles:

```javascript
db.grantRolesToUser("terraform_user", [
  { role: "userAdmin", db: "admin" }
])
```

### Circular Role Inheritance

MongoDB doesn't allow circular role inheritance. Ensure your role hierarchy doesn't create cycles:

```terraform
# This would create a circular dependency if role_a inherits from role_b
# and role_b inherits from role_a
```
