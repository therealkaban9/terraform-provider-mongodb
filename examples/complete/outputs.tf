output "database_name" {
  description = "Name of the created database"
  value       = mongodb_database.app.name
}

output "database_id" {
  description = "Database ID"
  value       = mongodb_database.app.id
}

output "app_service_user" {
  description = "Application service username"
  value       = mongodb_user.app_service.username
}

output "analytics_user" {
  description = "Analytics username"
  value       = mongodb_user.analytics.username
}

output "job_processor_user" {
  description = "Job processor username"
  value       = mongodb_user.job_processor.username
}

output "admin_user" {
  description = "Admin username"
  value       = mongodb_user.admin.username
}

output "custom_roles" {
  description = "Custom roles created"
  value = {
    app_service       = mongodb_role.app_service.role_name
    analytics_reader  = mongodb_role.analytics_reader.role_name
    job_processor     = mongodb_role.job_processor.role_name
  }
}
