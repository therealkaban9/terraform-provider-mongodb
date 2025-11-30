# Complete MongoDB Provider Example

This example demonstrates a complete setup for a production application using the MongoDB Terraform provider.

## What This Example Creates

1. **Database**: A production database with collation settings
2. **Custom Roles**:
   - `appServiceRole` - Full access to application collections
   - `analyticsReader` - Read-only access for analytics
   - `jobProcessor` - Special access for background jobs
3. **Users**:
   - Application service user with full access
   - Analytics user with read-only access
   - Job processor with specific permissions
   - Admin user with database management permissions

## Prerequisites

- Terraform >= 1.5.0
- MongoDB instance (local or Atlas)
- MongoDB admin credentials

## Usage

1. Set up environment variables for passwords:

```bash
export TF_VAR_admin_password="secure_admin_password"
export TF_VAR_app_service_password="secure_app_password"
export TF_VAR_analytics_password="secure_analytics_password"
export TF_VAR_job_processor_password="secure_job_password"
```

2. Or create a `terraform.tfvars` file:

```hcl
mongodb_connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
database_name             = "production_app"
admin_username            = "db_admin"
admin_password            = "secure_admin_password"
app_service_password      = "secure_app_password"
analytics_password        = "secure_analytics_password"
job_processor_password    = "secure_job_password"
```

3. Initialize and apply:

```bash
terraform init
terraform plan
terraform apply
```

## Testing Locally with Docker

1. Start MongoDB:

```bash
docker run -d \
  --name mongodb \
  -p 27017:27017 \
  -e MONGO_INITDB_ROOT_USERNAME=admin \
  -e MONGO_INITDB_ROOT_PASSWORD=password \
  mongo:7.0
```

2. Apply the configuration:

```bash
export TF_VAR_mongodb_connection_string="mongodb://admin:password@localhost:27017/?authSource=admin"
export TF_VAR_admin_password="admin123"
export TF_VAR_app_service_password="app123"
export TF_VAR_analytics_password="analytics123"
export TF_VAR_job_processor_password="job123"

terraform apply
```

3. Test the users:

```bash
# Test app service user
docker exec -it mongodb mongosh \
  -u app_service \
  -p app123 \
  --authenticationDatabase production_app

# Test analytics user
docker exec -it mongodb mongosh \
  -u analytics_user \
  -p analytics123 \
  --authenticationDatabase production_app

# Test job processor user
docker exec -it mongodb mongosh \
  -u job_processor \
  -p job123 \
  --authenticationDatabase production_app
```

## Outputs

After applying, you'll see:

- Database name and ID
- Created usernames
- Custom role names

## Clean Up

```bash
terraform destroy
```

Then stop and remove the MongoDB container:

```bash
docker stop mongodb
docker rm mongodb
```

## Architecture

```
┌─────────────────────────────────────────────────┐
│           MongoDB Database (production_app)      │
├─────────────────────────────────────────────────┤
│                                                  │
│  Roles:                                         │
│  ├─ appServiceRole (full access)               │
│  ├─ analyticsReader (read-only)                │
│  └─ jobProcessor (jobs + read-only)            │
│                                                  │
│  Users:                                         │
│  ├─ app_service → appServiceRole               │
│  ├─ analytics_user → analyticsReader           │
│  ├─ job_processor → jobProcessor               │
│  └─ db_admin → dbOwner + userAdmin             │
│                                                  │
└─────────────────────────────────────────────────┘
```

## Best Practices Demonstrated

1. **Least Privilege**: Each user has only the permissions they need
2. **Role Hierarchy**: Job processor inherits from built-in `read` role
3. **Sensitive Data**: Passwords are marked as sensitive
4. **Resource Dependencies**: Users depend on roles, roles depend on database
5. **Collation Settings**: Database configured with appropriate locale

## Security Notes

- Never commit `terraform.tfvars` with real passwords
- Use a secrets manager (Vault, AWS Secrets Manager, etc.) in production
- Regularly rotate passwords
- Monitor user access and audit logs
- Use strong passwords with high entropy
