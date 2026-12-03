locals {

  external_secrets_crd_yamls = {
    cluster_external_secrets = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/external-secrets.io_clusterexternalsecrets.yaml"
    cluster_push_secrets     = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/external-secrets.io_clusterpushsecrets.yaml"
    cluster_secret_stores    = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/external-secrets.io_clustersecretstores.yaml"

    external_secrets = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/external-secrets.io_externalsecrets.yaml"
    push_secrets     = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/external-secrets.io_pushsecrets.yaml"
    secret_stores    = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/external-secrets.io_secretstores.yaml"

    cluster_generators = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/generators.external-secrets.io_clustergenerators.yaml"
    generator_states   = "https://raw.githubusercontent.com/external-secrets/external-secrets/refs/tags/${var.external_secrets_operator_crd_version}/config/crds/bases/generators.external-secrets.io_generatorstates.yaml"
  }
}

data "http" "external_secrets_crd_yamls" {
  for_each = local.external_secrets_crd_yamls
  url      = each.value
}

# Prometheus crd yaml pulled from kube-prometheus-stack helm chart.
# Update local variable `prometheus_operator_crd_version` to manage the crd version
resource "kubectl_manifest" "external_secrets_operator_crds" {
  server_side_apply = true
  for_each          = data.http.external_secrets_crd_yamls
  yaml_body         = each.value["response_body"]
}

