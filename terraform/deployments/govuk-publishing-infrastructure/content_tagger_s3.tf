locals {
  content_tagger_s3_bucket_name = "govuk-${var.govuk_environment}-content-tagger"
  content_tagger_s3_bucket_arn  = "arn:aws:s3:::${local.content_tagger_s3_bucket_name}"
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

# IAM role for content-tagger, assumed via IRSA by the content-tagger k8s
# ServiceAccount (configured in govuk-helm-charts charts/app-config).

data "aws_iam_policy_document" "content_tagger_role_assume" {
  statement {
    effect = "Allow"
    actions = [
      "sts:TagSession",
      "sts:AssumeRoleWithWebIdentity"
    ]
    principals {
      type        = "Federated"
      identifiers = [data.tfe_outputs.cluster_infrastructure.nonsensitive_values.cluster_oidc_provider_arn]
    }
    condition {
      test     = "StringEquals"
      variable = "${data.tfe_outputs.cluster_infrastructure.nonsensitive_values.cluster_oidc_provider}:sub"
      values   = ["system:serviceaccount:apps:content-tagger"]
    }
  }
}

resource "aws_iam_role" "content_tagger" {
  name               = "content-tagger-${var.govuk_environment}"
  assume_role_policy = data.aws_iam_policy_document.content_tagger_role_assume.json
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

resource "aws_iam_role_policy_attachment" "content_tagger_s3_access" {
  role       = aws_iam_role.content_tagger.name
  policy_arn = aws_iam_policy.content_tagger_s3_access.arn
}
