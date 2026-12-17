variable "ckan_service_account_namespace" {
  type        = string
  description = "Namespace in which the CKAN service account resides"
  default     = "datagovuk"
}

variable "ckan_service_account_name" {
  type        = string
  description = "Name of the service account CKAN will use"
  default     = "ckan"
}

variable "datagovuk_namespace" {
  type        = string
  description = "Name of the namespace to create for ArgoCD to deploy DGU apps into by default."
  default     = "datagovuk"
}

variable "organogram_bucket_cors_origins" {
  type        = list(string)
  description = "List of allowed origins for CORS for organogram bucket"
  default = [
    "https://data.gov.uk",
    "https://www.data.gov.uk",
    "https://staging.data.gov.uk",
    "https://www.staging.data.gov.uk",
    "https://integration.data.gov.uk",
    "https://www.integration.data.gov.uk",
    "https://find.eks.production.govuk.digital",
    "https://find.eks.integration.govuk.digital",
    "https://find.eks.staging.govuk.digital"
  ]
}

# Variables for rate limiting configuration
variable "find_rate_limit_per_5min" {
  description = "Rate limit for Find app per IP per 5 minutes"
  type        = number
  default     = 100
}

variable "find_rate_limit_warning_per_5min" {
  description = "Warning threshold before blocking (this is for monitoring only)"
  type        = number
  default     = 80
}

variable "waf_log_retention_days" {
  description = "CloudWatch log retention for WAF logs in days"
  type        = number
  default     = 30
}

# Variables for CKAN rate limiting configuration
variable "ckan_rate_limit_per_5min" {
  description = "Rate limit for CKAN app per IP per 5 minutes"
  type        = number
  default     = 1000
}

variable "ckan_rate_limit_warning_per_5min" {
  description = "Warning threshold before blocking (this is for monitoring only)"
  type        = number
  default     = 800
}

variable "enable_cross_account_database_backup_sync" {
  description = "Whether this environment should support syncing its database backups to the new NDL AWS account"
  type        = bool
  default     = false
}

variable "cross_account_database_backup_sync_target_s3_bucket_arn" {
  description = "The ARN of the AWS S3 bucket the backups will be synchronised to. This must be null if enable_cross_account_database_backup_sync is false"
  type        = string
  nullable    = true
  default     = null

  validation {
    condition = (
      (!var.enable_cross_account_database_backup_sync && var.cross_account_database_backup_sync_target_s3_bucket_arn == null)
      || (var.enable_cross_account_database_backup_sync && var.cross_account_database_backup_sync_target_s3_bucket_arn != null)
    )
    error_message = "if enable_cross_account_database_backup_sync is true, cross_account_database_backup_sync_target_s3_bucket_arn must be set. Otherwise it must be null."
  }
}

variable "enable_cross_account_opensearch_access" {
  description = "Whether this environment should support accessing the cross-account OpenSearch domain"
  type        = bool
  default     = false
}

variable "cross_account_opensearch_domain_arn" {
  description = "The ARN of the cross-account OpenSearch domain CKAN should access. Set to null to disable access."
  type        = string
  nullable    = true
  default     = null

  validation {
    condition = (
      var.cross_account_opensearch_domain_arn == null
      || can(regex("^arn:[^:]+:es:[^:]+:[0-9]{12}:domain/.+$", var.cross_account_opensearch_domain_arn))
    )
    error_message = "cross_account_opensearch_domain_arn must be null or an OpenSearch domain ARN."
  }
}

variable "cross_account_opensearch_endpoint" {
  description = "The hostname of the private cross-account OpenSearch endpoint to allow from the datagovuk service account. Set to null to disable access."
  type        = string
  nullable    = true
  default     = null

  validation {
    condition = (
      var.cross_account_opensearch_endpoint == null
      || can(regex("^[A-Za-z0-9.-]+$", var.cross_account_opensearch_endpoint))
    )
    error_message = "cross_account_opensearch_endpoint must be null or a hostname without a URL scheme."
  }
}
