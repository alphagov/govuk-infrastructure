data "aws_route53_zone" "tools_govuk_digital" {
  zone_id = data.terraform_remote_state.account_wide.outputs.tools_govuk_digital_zone_id
}
resource "kubernetes_namespace_v1" "external_dns" {
  metadata {
    name = local.external_dns_ns
    labels = {
      "app.kubernetes.io/managed-by" = "Terraform"
      # https://kubernetes-sigs.github.io/aws-load-balancer-controller/latest/deploy/pod_readiness_gate/
      "elbv2.k8s.aws/pod-readiness-gate-inject" = "enabled"
      "pod-security.kubernetes.io/audit"        = "restricted"
      "pod-security.kubernetes.io/enforce"      = "restricted"
      "pod-security.kubernetes.io/warn"         = "restricted"
    }
  }
}

resource "helm_release" "external_dns" {
  name       = "external-dns"
  repository = "https://kubernetes-sigs.github.io/external-dns"
  chart      = "external-dns"
  version    = "1.22.0"
  namespace  = kubernetes_namespace_v1.external_dns.id

  values = [yamlencode({
    provider = {
      name = "aws"
    }
    env = [
      {
        name  = "AWS_DEFAULT_REGION"
        value = data.aws_region.current.region
      }
    ]
    extraArgs = ["--aws-zone-type=public"]
    serviceAccount = {
      name = "external-dns"
      annotations = {
        "eks.amazonaws.com/role-arn" = module.external_dns_iam_role.arn
      }
    }
    automountServiceAccountToken = true
    serviceMonitor = {
      enabled = true
    }
    revisionHistoryLimit = 10
    txtOwnerId           = "govuk"
    domainFilters = [
      data.aws_route53_zone.tools_govuk_digital.name
    ]
    annotationPrefix   = "external-dns.alpha.kubernetes.io/"
    policy             = "upsert-only"
    interval           = "5m"
    triggerLoopOnEvent = true
  })]
}
