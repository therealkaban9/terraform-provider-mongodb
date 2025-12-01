---
page_title: "mongodb_database Resource"
description: |-
  Manages a MongoDB database with optional collation settings
subcategory: "Compute"
---

# mongodb_database

Manages a MongoDB database. The database is created with optional collation settings that define string comparison rules.

## Example Usage

### Basic Database

```terraform
resource "mongodb_database" "example" {
  name = "my_application_db"
}
```

### Database with Collation

```terraform
resource "mongodb_database" "example" {
  name = "my_application_db"

  collation {
    locale   = "en_US"
    strength = 2
  }
}
```

### Database with Advanced Collation

```terraform
resource "mongodb_database" "french_db" {
  name = "french_application"

  collation {
    locale           = "fr"
    strength         = 1
    case_first       = "upper"
    numeric_ordering = true
  }
}
```

## Argument Reference

The following arguments are supported:

- `name` (Required, String) The name of the database. This must be unique within the MongoDB instance. Changing this forces a new resource to be created.
  - Cannot be empty
  - Cannot contain spaces or special characters (only alphanumeric, underscores, and hyphens)
  - Cannot be a reserved name (`admin`, `local`, `config`)
  - Maximum length: 64 characters

### Collation Block

The `collation` block supports:

- `locale` (Required, String) The locale for the collation. Examples: `en_US`, `fr`, `de`, `zh`. See [MongoDB Collation Locales](https://www.mongodb.com/docs/manual/reference/collation-locales-defaults/) for available locales.

- `strength` (Optional, Number) The level of comparison to perform. Defaults to 3.
  - `1` - Primary level (base characters)
  - `2` - Secondary level (accents)
  - `3` - Tertiary level (case and variants)
  - `4` - Quaternary level (punctuation)
  - `5` - Identical level (Unicode code points)

- `case_level` (Optional, Boolean) Whether to include case comparison at strength level 1 and 2. Defaults to `false`.

- `case_first` (Optional, String) Sort order of case differences. Options: `upper`, `lower`, `off`. Defaults to `off`.

- `numeric_ordering` (Optional, Boolean) Whether to compare numeric strings as numbers. Defaults to `false`.

- `alternate` (Optional, String) Whether whitespace and punctuation are considered base characters. Options: `non-ignorable`, `shifted`. Defaults to `non-ignorable`.

- `max_variable` (Optional, String) Characters affected by `alternate: shifted`. Options: `punct`, `space`. Defaults to `punct`.

- `backwards` (Optional, Boolean) Whether strings with diacritics sort from back of the string. Defaults to `false`.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` (String) The database identifier (same as name).

## Import

Databases can be imported using the database name:

```bash
terraform import mongodb_database.example my_application_db
```

## Notes

### Collation Limitations

- Collation settings cannot be changed after database creation
- Changing any collation setting will force recreation of the database
- Deleting a database will delete all collections and data within it

### Reserved Names

The following database names are reserved and cannot be used:
- `admin` - Administrative database
- `local` - Local database for replica set configuration
- `config` - Configuration database for sharded clusters

### Best Practices

1. **Use descriptive names**: Choose database names that clearly indicate their purpose
2. **Plan collation carefully**: Collation cannot be changed after creation
3. **Consider localization**: Set appropriate locale for your application's language
4. **Test before production**: Test collation behavior with sample data

## Example: Complete Application Setup

```terraform
resource "mongodb_database" "app" {
  name = "production_app"

  collation {
    locale   = "en_US"
    strength = 2
  }
}

resource "mongodb_user" "app_user" {
  username = "app_service"
  password = var.app_password
  database = mongodb_database.app.name

  roles {
    role     = "readWrite"
    database = mongodb_database.app.name
  }
}

resource "mongodb_role" "app_custom_role" {
  role_name = "appRole"
  database  = mongodb_database.app.name

  privileges {
    resource {
      database   = mongodb_database.app.name
      collection = ""
    }
    actions = ["find", "insert", "update", "remove"]
  }
}
```
