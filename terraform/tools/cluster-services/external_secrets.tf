resource "kubernetes_namespace_v1" "external_secrets" {
  metadata {
    name = local.external_secrets_ns
    labels = {
      "app.kubernetes.io/managed-by" = "Terraform"
      # https://kubernetes-sigs.github.io/aws-load-balancer-controller/latest/deploy/pod_readiness_gate/
      "elbv2.k8s.aws/pod-readiness-gate-inject" = "enabled"
      "pod-security.kubernetes.io/audit"        = "privileged"
      "pod-security.kubernetes.io/enforce"      = "privileged"
      "pod-security.kubernetes.io/warn"         = "privileged"
    }
  }

  depends_on = [helm_release.aws_lb_controller]
}

resource "helm_release" "external_secrets" {
  name             = "external-secrets"
  repository       = "https://charts.external-secrets.io"
  chart            = "external-secrets"
  version          = "2.15.0"
  namespace        = kubernetes_namespace_v1.external_secrets.id
  create_namespace = false
  values = [yamlencode({
    installCRDs  = false
    replicaCount = 1
    serviceAccount = {
      name = local.external_secrets_service_account_name
      annotations = {
        "eks.amazonaws.com/role-arn" = module.external_secrets_iam_role.arn
      }
    }
    serviceMonitor = {
      enabled = true
    }
    certController = {
      replicaCount = 1
    }
    webhook = {
      replicaCount = 1
    }
  })]
}

resource "helm_release" "cluster_secret_store" {
  # We require the CRD for ClusterSecretStore from helm_release.external_secrets
  # before this resource can be created.

  name       = "cluster-secret-store"
  repository = "https://alphagov.github.io/govuk-helm-charts/"
  chart      = "cluster-secret-store"
  version    = "0.3.0"
  namespace  = kubernetes_namespace_v1.external_secrets.id
  timeout    = var.helm_timeout_seconds
  values = [yamlencode({
    awsRegion          = data.aws_region.current.region
    serviceAccountName = local.external_secrets_service_account_name
  })]

  depends_on = [helm_release.external_secrets]
}

