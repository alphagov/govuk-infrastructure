locals {
  db_creds = jsondecode(data.aws_secretsmanager_secret_version.db_user_val.secret_string)
}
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

data "aws_secretsmanager_secret" "db_user" {
  arn = module.database.db_user_creds_arn
}

data "aws_secretsmanager_secret_version" "db_user_val" {
  secret_id = data.aws_secretsmanager_secret.db_user.id
}


resource "helm_release" "concourse" {
  name       = "concourse"
  repository = "https://concourse-charts.storage.googleapis.com"
  chart      = "concourse"
  version    = "20.3.3"
  namespace  = kubernetes_namespace_v1.concourse.id
  # timeout          = var.helm_timeout_seconds
  values = [yamlencode({
    postgresql = {
      enabled      = false
      customPgData = "/var/lib/postgresql/data/18"
      auth = {
        user     = local.db_creds["user"]
        password = local.db_creds["password"]
        database = local.db_creds["dbname"]
      }
    }
    concourse = {
      web = {
        externalUrl = "https://concourse.tools.govuk.digital"
      }
    }
    web = {
      postgres = {
        host    = local.db_creds["host"]
        port    = local.db_creds["port"]
        sslmode = "required"
      }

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
              key  = "value"
            }
          }
          name = "CONCOURSE_ADD_LOCAL_USER"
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
