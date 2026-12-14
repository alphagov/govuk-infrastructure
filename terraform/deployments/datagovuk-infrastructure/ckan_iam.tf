module "ckan_iam_role" {
  source             = "../../shared-modules/iam-role"
  name               = "${var.ckan_service_account_name}-${local.cluster_id}"
  use_name_prefix    = false
  description        = "Role for CKAN S3 access. Corresponds to ${var.ckan_service_account_namespace}/${var.ckan_service_account_name} k8s ServiceAccount."
  enable_oidc        = true
  oidc_provider_urls = [local.oidc_provider]
  policies = merge(
    {
      "${aws_iam_policy.ckan.name}" = aws_iam_policy.ckan.arn
    },
    var.cross_account_opensearch_domain_arn == null ? {} : {
      (aws_iam_policy.ckan_cross_account_opensearch[0].name) = aws_iam_policy.ckan_cross_account_opensearch[0].arn
    }
  )
  oidc_subjects = ["system:serviceaccount:${var.ckan_service_account_namespace}:${var.ckan_service_account_name}"]
}

resource "aws_iam_policy" "ckan" {
  name        = "EKS-CKAN-${local.cluster_id}"
  description = "EKS ${var.ckan_service_account_name} policy for cluster ${local.cluster_id}"
  policy      = data.aws_iam_policy_document.ckan.json
}

data "aws_iam_policy_document" "ckan" {
  statement {
    sid     = "ckanS3Access"
    effect  = "Allow"
    actions = ["s3:*"]

    resources = [
      module.secure_s3_bucket_datagovuk-organogram.arn,
      "${module.secure_s3_bucket_datagovuk-organogram.arn}/*"
    ]
  }
}
