locals {
  hubble_log_s3_bucket_name = "hubble-logs-${var.govuk_environment}-${data.aws_caller_identity.current.account_id}-${data.aws_region.current.region}-an"
  hubble_log_s3_path_prefix = "logs/network-mapping"
  hubble_log_s3_file_format = "json_lines"
}

module "hubble_logs_bucket" {
  source = "../../shared-modules/s3"

  name              = local.hubble_log_s3_bucket_name
  govuk_environment = var.govuk_environment
}
