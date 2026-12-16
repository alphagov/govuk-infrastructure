locals {
  content_tagger_s3_bucket_name       = "govuk-${var.govuk_environment}-content-tagger"
  content_tagger_s3_bucket_arn        = "arn:aws:s3:::${local.content_tagger_s3_bucket_name}"
  content_tagger_service_account_name = "content-tagger"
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

data "aws_iam_policy_document" "content_tagger_s3_access" {
  statement {
    sid    = "AllowContentTaggerBucketAccess"
    effect = "Allow"
    actions = [
      "s3:ListBucket",
      "s3:GetBucketLocation"
    ]
    resources = [local.content_tagger_s3_bucket_arn]
  }
  statement {
    sid    = "AllowContentTaggerObjectAccess"
    effect = "Allow"
    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:DeleteObject"
    ]
    resources = ["${local.content_tagger_s3_bucket_arn}/*"]
  }
}

resource "aws_iam_policy" "content_tagger_s3_access" {
  name        = "content_tagger_s3_access_${var.govuk_environment}"
  path        = "/"
  description = "Policy to allow content-tagger access to its S3 bucket"

  policy = data.aws_iam_policy_document.content_tagger_s3_access.json
}

module "content_tagger_iam_role" {
  source = "../../shared-modules/iam-role-for-service-accounts"

  name            = "${local.content_tagger_service_account_name}-${var.govuk_environment}"
  use_name_prefix = false
  description     = "Role for content-tagger application. Corresponds to ${local.content_tagger_service_account_name} k8s ServiceAccount."

  policies = {
    "${aws_iam_policy.content_tagger_s3_access.name}" = aws_iam_policy.content_tagger_s3_access.arn
  }

  oidc_providers = {
    main = {
      provider_arn               = data.tfe_outputs.cluster_infrastructure.nonsensitive_values.cluster_oidc_provider_arn
      namespace_service_accounts = ["apps:${local.content_tagger_service_account_name}"]
    }
  }
}
