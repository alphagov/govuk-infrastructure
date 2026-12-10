terraform {
  cloud {
    organization = "govuk"
    workspaces {
      tags = ["concourse-deployment", "concourse", "tools"]
    }
  }

  required_version = "~> 1.17"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.69"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "-> 3.3"
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.8"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 3.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.8"
    }
  }
}

provider "aws" {
  region = "eu-west-1"
  default_tags {
    tags = {
      product              = "govuk"
      system               = "govuk-platform-engineering"
      service              = "concourse"
      environment          = "tools"
      owner                = "govuk-platform-engineering@digital.cabinet-office.gov.uk"
      repository           = "govuk-infrastructure"
      terraform-deployment = basename(abspath(path.root))
    }
  }
}

data "aws_eks_cluster_auth" "cluster" {
  name = data.tfe_outputs.cluster_init.nonsensitive_values.cluster_name
}

provider "kubernetes" {
  host = data.tfe_outputs.cluster_init.nonsensitive_values.cluster_endpoint

  token                  = data.aws_eks_cluster_auth.cluster.token
  cluster_ca_certificate = base64decode(data.tfe_outputs.cluster_init.nonsensitive_values.cluster_ca_base64)

}

provider "helm" {
  kubernetes = {
    host = data.tfe_outputs.cluster_init.nonsensitive_values.cluster_endpoint

    token                  = data.aws_eks_cluster_auth.cluster.token
    cluster_ca_certificate = base64decode(data.tfe_outputs.cluster_init.nonsensitive_values.cluster_ca_base64)
  }
}
