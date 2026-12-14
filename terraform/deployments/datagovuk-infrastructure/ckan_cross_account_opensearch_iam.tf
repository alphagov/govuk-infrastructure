resource "aws_iam_policy" "ckan_cross_account_opensearch" {
  count = var.cross_account_opensearch_domain_arn == null ? 0 : 1

  name        = "EKS-CKAN-CrossAccount-OpenSearch-${local.cluster_id}"
  description = "Allow CKAN to query and index documents in a cross-account OpenSearch domain"
  policy      = data.aws_iam_policy_document.ckan_cross_account_opensearch[0].json
}

data "aws_iam_policy_document" "ckan_cross_account_opensearch" {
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
    resources = ["${var.cross_account_opensearch_domain_arn}/*"]
  }
}
