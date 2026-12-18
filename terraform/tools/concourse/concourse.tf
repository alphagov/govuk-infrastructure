resource "kubernetes_namespace_v1" "concourse" {
  metadata {
    name = "concourse"
    labels = {
      "app.kubernetes.io/managed-by" = "Terraform"
      # https://kubernetes-sigs.github.io/aws-load-balancer-controller/latest/deploy/pod_readiness_gate/
      "elbv2.k8s.aws/pod-readiness-gate-inject" = "enabled"
      "pod-security.kubernetes.io/audit"        = "restricted"
      "pod-security.kubernetes.io/enforce"      = "restricted"
      "pod-security.kubernetes.io/warn"         = "restricted"
    }
  }

  depends_on = [module.database]
}

resource "helm_release" "concourse" {
  name       = "concourse"
  repository = "https://concourse-charts.storage.googleapis.com"
  chart      = "concourse"
  version    = "20.3.3"
  namespace  = kubernetes_namespace_v1.concourse.id
  # timeout          = var.helm_timeout_seconds
  values = [yamlencode({
    concourse = {
      web = {
        externalUrl = "https://concourse.tools.govuk.digital"
      }
    }
    web = {
      ingress = {
        enabled = true
        annotations = {
          "alb.ingress.kubernetes.io/listen-ports" = "[{\"HTTP\":80},{\"HTTPS\":443}]"
          "alb.ingress.kubernetes.io/scheme"       = "internet-facing"
          "alb.ingress.kubernetes.io/ssl-policy"   = "ELBSecurityPolicy-TLS13-1-2-PQ-2025-09"
          "alb.ingress.kubernetes.io/ssl-redirect" = "443"
          "alb.ingress.kubernetes.io/target-type"  = "ip"
        }
        hosts = [
          "concourse.tools.govuk.digital"
        ]
      }

      auth = {
        mainTeam = {
          localUser = "admin"
        }
      }

      env = [
        {
          valueFrom = {
            secretKeyRef = {
              name = kubernetes_secret_v1.concourse_local_user_password.metadata[0].name
              key  = "host"
            }
          }
          name = "CONCOURSE_POSTGRES_HOST"
        },
        {
          valueFrom = {
            secretKeyRef = {
              name = kubernetes_secret_v1.concourse_local_user_password.metadata[0].name
              key  = "user"
            }
          }
          name = "CONCOURSE_POSTGRES_USER"
        },
        {
          valueFrom = {
            secretKeyRef = {
              name = kubernetes_secret_v1.concourse_local_user_password.metadata[0].name
              key  = "password"
            }
          }
          name = "CONCOURSE_POSTGRES_PASSWORD"
        }
      ]
    }
  })]
}

resource "kubernetes_secret_v1" "concourse_local_user_password" {

  metadata {
    name      = "concourse-web-user"
    namespace = kubernetes_namespace_v1.concourse.id
  }
  data = {
    value = "admin:${random_password.concourse_local_user_password.result}"
  }
}

resource "random_password" "concourse_local_user_password" {
  length  = 20
  special = false
}
