---
page_title: "mongodb_user Resource"
description: |-
  Manages a MongoDB user with role-based access control.
subcategory: "Compute"
---

# mongodb_user managed

Manages a MongoDB user with authentication credentials and role assignments. Users are authenticated against a specific database and can be granted roles across multiple databases.

## Example Usage

### Basic User with Built-in Role

```terraform
resource "mongodb_user" "app_user" {
  username = "app_service"
  password = "secure_password"
  database = "my_database"

  roles {
    role     = "readWrite"
    database = "my_database"
  }
}
```

### User with Multiple Roles

```terraform
resource "mongodb_user" "admin_user" {
  username = "db_admin"
  password = var.admin_password
  database = "admin"

  roles {
    role     = "readWrite"
    database = "app_database"
  }

  roles {
    role     = "read"
    database = "analytics_database"
  }

  roles {
    role     = "dbAdmin"
    database = "app_database"
  }
}
```

### User with Custom Role

```terraform
resource "mongodb_role" "custom_role" {
  role_name = "dataProcessor"
  database  = "production"

  privileges {
    resource {
      database   = "production"
      collection = "events"
    }
    actions = ["find", "insert", "update"]
  }
}

resource "mongodb_user" "processor" {
  username = "event_processor"
  password = var.processor_password
  database = "production"

  roles {
    role     = mongodb_role.custom_role.role_name
    database = mongodb_role.custom_role.database
  }
}
```

## Argument Reference

The following arguments are supported:

- `username` (Required, String) The username for authentication. Changing this forces a new resource to be created.
  - Must be unique within the authentication database
  - Cannot be empty
  - Cannot contain special characters that are invalid in MongoDB usernames

- `password` (Required, String, Sensitive) The password for authentication. This value is marked as sensitive and will not be displayed in logs or output.
  - Changing the password will update the user without recreation
  - Consider using strong passwords with mix of characters

- `database` (Required, String) The authentication database where the user is created. Changing this forces a new resource to be created.
  - Common values: `admin` for administrative users, or application-specific database names
  - The user can be granted roles in databases other than the authentication database

### Roles Block

The `roles` block is required and can be specified multiple times. Each block supports:

- `role` (Required, String) The name of the role to grant. Can be either:
  - Built-in role (e.g., `read`, `readWrite`, `dbAdmin`, `userAdmin`)
  - Custom role defined via `mongodb_role` resource

- `database` (Required, String) The database where the role is defined or applies.

### Built-in Roles

MongoDB provides several built-in roles:

**Database User Roles:**
- `read` - Read data on all non-system collections
- `readWrite` - Read and write data on all non-system collections

**Database Administration Roles:**
- `dbAdmin` - Database administration tasks
- `dbOwner` - Perform any administrative action on the database
- `userAdmin` - Create and modify roles and users

**Cluster Administration Roles:**
- `clusterAdmin` - Greatest cluster management access
- `clusterManager` - Cluster management and monitoring actions
- `clusterMonitor` - Read-only access to monitoring tools
- `hostManager` - Monitor and manage servers

**All-Database Roles:**
- `readAnyDatabase` - Read data on all databases
- `readWriteAnyDatabase` - Read and write data on all databases
- `userAdminAnyDatabase` - User administration on all databases
- `dbAdminAnyDatabase` - Database administration on all databases

**Superuser Roles:**
- `root` - Full access to all resources

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` (String) The user identifier in format `database/username`.

## Import

Users can be imported using the format `database/username`:

```bash
terraform import mongodb_user.app_user my_database/app_service
```

**Note:** When importing, you'll need to set the password in your configuration. The actual password cannot be retrieved from MongoDB.

## Password Management

### Password Updates

Passwords can be updated by changing the `password` argument:

```terraform
resource "mongodb_user" "app_user" {
  username = "app_service"
  password = var.new_password  # Update this value
  database = "my_database"

  roles {
    role     = "readWrite"
    database = "my_database"
  }
}
```

### Using Variables for Passwords

It's recommended to use Terraform variables for passwords:

```terraform
variable "app_password" {
  type      = string
  sensitive = true
}

resource "mongodb_user" "app_user" {
  username = "app_service"
  password = var.app_password
  database = "my_database"

  roles {
    role     = "readWrite"
    database = "my_database"
  }
}
```

### Using Secret Management

For production environments, integrate with secret management systems:

```terraform
data "vault_generic_secret" "mongodb_password" {
  path = "secret/mongodb/app_password"
}

resource "mongodb_user" "app_user" {
  username = "app_service"
  password = data.vault_generic_secret.mongodb_password.data["password"]
  database = "my_database"

  roles {
    role     = "readWrite"
    database = "my_database"
  }
}
```

## Examples

### Read-Only Analyst User

```terraform
resource "mongodb_user" "analyst" {
  username = "data_analyst"
  password = var.analyst_password
  database = "analytics"

  roles {
    role     = "read"
    database = "production"
  }

  roles {
    role     = "read"
    database = "analytics"
  }
}
```

### Application Service User

```terraform
resource "mongodb_user" "app" {
  username = "app_service"
  password = var.app_password
  database = "admin"

  roles {
    role     = "readWrite"
    database = "application"
  }

  roles {
    role     = "read"
    database = "reference_data"
  }
}
```

### Database Administrator

```terraform
resource "mongodb_user" "dba" {
  username = "database_admin"
  password = var.dba_password
  database = "admin"

  roles {
    role     = "dbAdminAnyDatabase"
    database = "admin"
  }

  roles {
    role     = "readWriteAnyDatabase"
    database = "admin"
  }
}
```

## Security Considerations

1. **Strong Passwords**: Use strong, randomly generated passwords
2. **Least Privilege**: Grant only the minimum required roles
3. **Separate Databases**: Create users in appropriate authentication databases
4. **Regular Rotation**: Implement password rotation policies
5. **Audit Access**: Monitor user access and activity
6. **Sensitive Data**: Mark passwords as sensitive in Terraform

## Troubleshooting

### User Already Exists

If you receive an error that the user already exists, you can import the existing user:

```bash
terraform import mongodb_user.app_user my_database/app_service
```

### Permission Denied

Ensure the MongoDB user used by the provider has sufficient permissions to create and manage users:

```javascript
db.grantRolesToUser("terraform_user", [
  { role: "userAdminAnyDatabase", db: "admin" }
])
```

### Password Not Updating

If the password doesn't seem to update, verify:
1. The user exists in MongoDB
2. The provider has permission to update users
3. The new password meets MongoDB's requirements
