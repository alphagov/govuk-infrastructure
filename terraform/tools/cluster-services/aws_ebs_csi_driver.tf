resource "kubernetes_namespace_v1" "ebs_csi_driver_ns" {
  metadata {
    name = local.ebs_csi_driver_ns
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

resource "helm_release" "aws_ebs_csi_driver" {
  name       = "aws-ebs-csi-driver"
  repository = "https://kubernetes-sigs.github.io/aws-ebs-csi-driver"
  chart      = "aws-ebs-csi-driver"
  version    = "2.70.0"
  namespace  = kubernetes_namespace_v1.ebs_csi_driver_ns.id
  timeout    = var.helm_timeout_seconds
  values = [yamlencode({
    controller = {
      securityContext = {
        seccompProfile = {
          type = "RuntimeDefault"
        }
        capabilities = {
          drop = ["ALL"]
        }
      }
      enableMetrics = true
      serviceAccount = {
        create = true
        name   = local.ebs_csi_driver_controller_service_account_name
        annotations = {
          "eks.amazonaws.com/role-arn" = module.aws_ebs_csi_driver_iam_role.arn
        }
      }
    }
    storageClasses = [
      {
        apiVersion = "storage.k8s.io/v1"
        kind       = "StorageClass"
        metadata = {
          name = "ebs-gp3"
          annotations = {
            "storageclass.kubernetes.io/is-default-class" = "true"
          }
        }
        provisioner = "ebs.csi.aws.com"
        parameters = {
          type = "gp3"
        }
        reclaimPolicy        = "Retain"
        volumeBindingMode    = "WaitForFirstConsumer"
        allowVolumeExpansion = true
      }
    ]
  })]

  depends_on = [helm_release.aws_lb_controller]
}

# Patch the obsolete gp2 StorageClass which EKS creates, so that we can set our
# own one as the default.
resource "kubernetes_annotations" "remove_default_storageclass" {
  depends_on  = [helm_release.aws_ebs_csi_driver]
  api_version = "storage.k8s.io/v1"
  kind        = "StorageClass"
  force       = "true"
  metadata { name = "gp2" }
  annotations = { "storageclass.kubernetes.io/is-default-class" = "false" }
}

