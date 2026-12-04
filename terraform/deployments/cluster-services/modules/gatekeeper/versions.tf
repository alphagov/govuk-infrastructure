terraform {
  required_version = ">= 1.17.0"
  required_providers {
    kubectl = {
      source  = "alekc/kubectl"
      version = "3.0.3"
    }
    time = {
      source  = "hashicorp/time"
      version = "0.14.2"
    }
  }
}
