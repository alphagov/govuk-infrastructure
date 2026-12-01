variable "gcp_project_id" {
  type        = string
  description = "GCP Project ID of the project to create infrastructure in, e.g. search-api-v2-integration"
}

variable "gcp_project_number" {
  type        = string
  description = "GCP Project number"
}

variable "gcp_env" {
  type        = string
  description = "GCP environment"
}

variable "gcp_analytics_project_id" {
  type        = string
  description = "GCP project ID for the project containing BigQuery analytics data"
  default     = "ga4-analytics-352613"
}

variable "gcp_region" {
  type        = string
  description = "GCP region to create non-global infrastructure in, e.g. europe-west2"
  default     = "europe-west2"
}

variable "aws_region" {
  type        = string
  description = "AWS region to create infrastructure in, e.g. eu-west-1"
  default     = "eu-west-1"
}

variable "discovery_engine_api_version" {
  type        = string
  description = "The version of the Discovery Engine API to use, e.g. v1alpha"
  # Defaulting to `v1alpha` as `v1beta` and `v1` APIs don't support all required features yet
  # (e.g. `completionConfig` management as of Jun 2025)
  default = "v1alpha"
}

variable "discovery_engine_location" {
  type        = string
  description = "GCP location to create Discovery Engine Datastore instance in, e.g. global"
  default     = "global"
}

variable "evaluation_create_requests" {
  type        = number
  description = "The maximum number of evaluation create requests per day for Discovery Engine"
  default     = 100
}

variable "complete_query_requests" {
  type        = number
  description = "The maximum number of complete query requests per minute for Discovery Engine"
  default     = 300
}

variable "discovery_engine_search_tier" {
  type        = string
  description = "The search feature tier of Discovery Engine"
  default     = "SEARCH_TIER_STANDARD"
}

variable "discovery_engine_search_add_ons" {
  type        = list(string)
  description = "The search add-on enabled for Discovery Engine, as part of the search config"
  default     = []
}

variable "create_service_account_token_creator_role" {
  type        = bool
  description = "Flag for creation of service account token creator role, to enable service account impersonation"
  default     = false
}

variable "allow_documents_purge" {
  type        = bool
  description = "Flag for whether documents purge is allowed"
  default     = false
}
