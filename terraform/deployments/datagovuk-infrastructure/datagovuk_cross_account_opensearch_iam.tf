locals {
  datagovuk_cross_account_access_opensearch_role_name            = "datagovuk-xaccount-access-opensearch-${local.cluster_id}"
  datagovuk_cross_account_access_opensearch_service_account_name = "datagovuk-xaccount-access-opensearch"
}

module "datagovuk_cross_account_access_opensearch_role" {
  count = var.enable_cross_account_opensearch_access ? 1 : 0

  source             = "../../shared-modules/iam-role"
  name               = local.datagovuk_cross_account_access_opensearch_role_name
  use_name_prefix    = false
  description        = "Role for datagovuk opensearch access. Corresponds to ${var.datagovuk_namespace}/${local.datagovuk_cross_account_access_opensearch_service_account_name} k8s ServiceAccount."
  enable_oidc        = true
  oidc_provider_urls = [local.oidc_provider]
  policies = {
    "${aws_iam_policy.datagovuk_cross_account_opensearch[0].name}" = aws_iam_policy.datagovuk_cross_account_opensearch[0].arn
  }
  oidc_subjects = ["system:serviceaccount:${var.datagovuk_namespace}:${local.datagovuk_cross_account_access_opensearch_service_account_name}"]
}

resource "aws_iam_policy" "datagovuk_cross_account_opensearch" {
  count = var.cross_account_opensearch_domain_arn == null ? 0 : 1

  name        = "EKS-DATAGOVUK-CrossAccount-OpenSearch-${local.cluster_id}"
  description = "Allow datagovuk to query and index documents in a cross-account OpenSearch domain"
  policy      = data.aws_iam_policy_document.datagovuk_cross_account_opensearch[0].json
}

data "aws_iam_policy_document" "datagovuk_cross_account_opensearch" {
  count = var.cross_account_opensearch_domain_arn == null ? 0 : 1

  statement {
    sid    = "QueryAndIndexDocuments"
    effect = "Allow"
    actions = [
      "es:ESHttpGet",
      "es:ESHttpHead",
      "es:ESHttpPost",
      "es:ESHttpPut"
    ]
    condition {
      test     = "Bool"
      variable = "aws:SecureTransport"
      values   = [true]
    }
    resources = ["${var.cross_account_opensearch_domain_arn}/*"]
  }
}
