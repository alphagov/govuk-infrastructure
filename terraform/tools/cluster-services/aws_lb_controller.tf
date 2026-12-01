resource "kubernetes_namespace_v1" "aws_lb_controller" {
  metadata {
    name = local.aws_lb_controller_ns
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

resource "helm_release" "aws_lb_controller" {
  name       = "aws-load-balancer-controller"
  repository = "https://aws.github.io/eks-charts"
  chart      = "aws-load-balancer-controller"
  version    = "3.6.3"
  namespace  = kubernetes_namespace_v1.aws_lb_controller.id
  timeout    = var.helm_timeout_seconds
  values = [yamlencode({
    clusterName        = data.tfe_outputs.cluster_init.nonsensitive_values.cluster_name
    defaultSSLPolicy   = "ELBSecurityPolicy-TLS13-1-2-2021-06"
    defaultTargetType  = "ip"
    ingressClass       = "aws-alb"
    ingressClassConfig = { default = true }
    ingressClassParams = { spec = { loadBalancerAttributes = [
      # TODO: factor out ALB attributes that are common to all of our ingresses.
      # https://docs.aws.amazon.com/elasticloadbalancing/latest/application/application-load-balancers.html#load-balancer-attributes
    ] } }
    securityContext = {
      seccompProfile = {
        type = "RuntimeDefault"
      }
      capabilities = {
        drop = ["ALL"]
      }
    }
    podDisruptionBudget = { minAvailable = 1 }
    replicaCount        = 3
    region              = data.aws_region.current.region
    serviceMonitor = {
      enabled = true
    }
    vpcId = data.tfe_outputs.networking.nonsensitive_values.vpc_id
    serviceAccount = {
      name = local.aws_lb_controller_service_account_name
      annotations = {
        "eks.amazonaws.com/role-arn" = module.aws_lb_controller_iam_role.arn
      }
    }
  })]
}
