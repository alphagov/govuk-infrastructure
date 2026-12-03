resource "kubernetes_namespace_v1" "reloader" {
  metadata {
    name = "reloader"
    labels = {
      "app.kubernetes.io/managed-by" = "Terraform"
      # https://kubernetes-sigs.github.io/aws-load-balancer-controller/latest/deploy/pod_readiness_gate/
      "elbv2.k8s.aws/pod-readiness-gate-inject" = "enabled"
      "pod-security.kubernetes.io/audit"        = "privileged"
      "pod-security.kubernetes.io/enforce"      = "privileged"
      "pod-security.kubernetes.io/warn"         = "privileged"
    }
  }

}

resource "helm_release" "reloader" {
  name       = "reloader"
  repository = "https://stakater.github.io/stakater-charts"
  chart      = "reloader"
  version    = "2.2.21"
  namespace  = kubernetes_namespace_v1.reloader.id

  values = [yamlencode({
    reloader = {
      readOnlyRootFilesystem = true
      reloadStrategy         = "annotations"
      podMonitor = {
        enabled = true
      }
      deployment = {
        containerSecurityContext = {
          capabilities = {
            drop = ["ALL"]
          }
        }
        allowPrivilegeEscalation = false
        readOnlyRootFilesystem   = true
      }
    }
  })]
}
