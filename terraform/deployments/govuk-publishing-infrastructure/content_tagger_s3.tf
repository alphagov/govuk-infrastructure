locals {
  content_tagger_s3_bucket_name = "govuk-${var.govuk_environment}-content-tagger"
  content_tagger_s3_bucket_arn  = "arn:aws:s3:::${local.content_tagger_s3_bucket_name}"
}

module "content_tagger_s3_bucket" {
  source = "../../shared-modules/s3"

  govuk_environment = var.govuk_environment
  name              = local.content_tagger_s3_bucket_name

  versioning_enabled   = true
  versioning_suspended = false

  enable_public_access_block = true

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

# IAM role for content-tagger to access the bucket
data "aws_iam_policy_document" "content_tagger_s3_access" {
  statement {
    sid = "AllowContentTaggerS3Access"

    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:DeleteObject",
      "s3:ListBucket",
      "s3:GetBucketLocation"
    ]

    resources = [
      local.content_tagger_s3_bucket_arn,
      "${local.content_tagger_s3_bucket_arn}/*"
    ]
  }
}

moved {
  from = aws_s3_bucket.content_tagger
  to   = module.content_tagger_s3_bucket.aws_s3_bucket.this
}

moved {
  from = aws_s3_bucket_versioning.content_tagger[0]
  to   = module.content_tagger_s3_bucket.aws_s3_bucket_versioning.this
}

moved {
  from = aws_s3_bucket_lifecycle_configuration.content_tagger[0]
  to   = module.content_tagger_s3_bucket.aws_s3_bucket_lifecycle_configuration.this[0]
}