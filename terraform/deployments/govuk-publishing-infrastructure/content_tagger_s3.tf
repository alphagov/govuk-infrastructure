locals {
  content_tagger_s3_bucket_name = "govuk-${var.govuk_environment}-content-tagger"
}

module "content_tagger_s3_bucket" {
  source = "../../shared-modules/s3"

  govuk_environment = var.govuk_environment
  name              = local.content_tagger_s3_bucket_name

  lifecycle_rules = [
    {
      id     = "Expire-temporary-files"
      status = "Enabled"

      filter = {
        prefix = "temp/"
      }

      expiration = {
        days = 1
      }
    },
    {
      id     = "Expire-processed-files"
      status = "Enabled"

      noncurrent_version_expiration = {
        noncurrent_days = 7
      }
    },
  ]

  tags = {
    System = "Content Tagger"
    Name   = "Content Tagger S3 bucket for ${var.govuk_environment}"
  }
}
