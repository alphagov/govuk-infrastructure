resource "kubernetes_manifest" "datagovuk_cross_account_opensearch_network_policy" {
  count = var.cross_account_opensearch_endpoint == null ? 0 : 1

  manifest = {
    apiVersion = "cilium.io/v2"
    kind       = "CiliumNetworkPolicy"
    metadata = {
      name      = "datagovuk-cross-account-opensearch"
      namespace = var.datagovuk_namespace
    }
    spec = {
      endpointSelector = {
        matchLabels = {
          "io.cilium.k8s.policy.serviceaccount" = local.datagovuk_cross_account_access_opensearch_service_account_name
        }
      }
      egress = [
        {
          toEndpoints = [{
            matchLabels = {
              "k8s:io.kubernetes.pod.namespace" = "kube-system"
              "k8s-app"                         = "kube-dns"
            }
          }]
          toPorts = [{
            ports = [
              {
                port     = "53"
                protocol = "UDP"
              },
              {
                port     = "53"
                protocol = "TCP"
              }
            ]
            rules = {
              dns = [{
                matchName = var.cross_account_opensearch_endpoint
              }]
            }
          }]
        },
        {
          toFQDNs = [{
            matchName = var.cross_account_opensearch_endpoint
          }]
          toPorts = [{
            ports = [{
              port     = "443"
              protocol = "TCP"
            }]
          }]
        }
      ]
    }
  }
}
