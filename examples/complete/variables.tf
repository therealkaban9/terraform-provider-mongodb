variable "mongodb_connection_string" {
  description = "MongoDB connection string"
  type        = string
  default     = "mongodb://admin:password@localhost:27017/?authSource=admin"
  sensitive   = true
}

variable "database_name" {
  description = "Name of the application database"
  type        = string
  default     = "production_app"
}

variable "admin_username" {
  description = "Admin username"
  type        = string
  default     = "db_admin"
}

variable "admin_password" {
  description = "Admin password"
  type        = string
  sensitive   = true
}

variable "app_service_password" {
  description = "Application service password"
  type        = string
  sensitive   = true
}

variable "analytics_password" {
  description = "Analytics user password"
  type        = string
  sensitive   = true
}

variable "job_processor_password" {
  description = "Job processor password"
  type        = string
  sensitive   = true
}
