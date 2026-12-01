// variables-common.tf
//
// This file contains variable blocks for all common variables.
// If a Terraform root requires any common variables, this file should be symlinked into the root.
// Variables specific to a particular root should be declared in the variables.tf file for that root.

// General

variable "govuk_environment" {
  type        = string
  description = "Name of the environment. Set to the cluster ID for ephemeral clusters."

  validation {
    condition = (
      contains(["production", "staging", "integration", "test"], var.govuk_environment) ||
      startswith(var.govuk_environment, "eph-")
    )

    error_message = "Environment name must be one of production, staging, integration, test, or start with eph- for ephemeral clusters."
  }
}

variable "publishing_service_domain" {
  type        = string
  description = "The publishing domain for this environment."
}

variable "force_destroy" {
  type        = bool
  default     = false
  description = "Whether to force destroy resources when removing Terraform resources."
}

// Networking

variable "vpc_cidr" {
  type        = string
  description = "IPv4 CIDR for VPC"

  validation {
    condition = cidrhost(var.vpc_cidr, 0) != null

    error_message = "vpc_cidr must be set to a valid CIDR."
  }
}

variable "eks_control_plane_subnets" {
  type        = map(object({ az = string, cidr = string }))
  description = "Map of {subnet_name: {az=<az>, cidr=<cidr>}} for the public subnets for the EKS control plane."

  validation {
    condition = [for subnet in var.eks_control_plane_subnets : cidrhost(subnet.cidr, 0)] != null

    error_message = "Invalid CIDR in eks_control_plane_subnets."
  }
}

variable "eks_public_subnets" {
  type        = map(object({ az = string, cidr = string }))
  description = "Map of {subnet_name: {az=<az>, cidr=<cidr>}} for the public subnets for the EKS worker nodes."

  validation {
    condition = [for subnet in var.eks_public_subnets : cidrhost(subnet.cidr, 0)] != null

    error_message = "Invalid CIDR in eks_public_subnets."
  }
}

variable "eks_private_subnets" {
  type        = map(object({ az = string, cidr = string }))
  description = "Map of {subnet_name: {az=<az>, cidr=<cidr>}} for the private subnets for the EKS worker nodes."

  validation {
    condition = [for subnet in var.eks_private_subnets : cidrhost(subnet.cidr, 0)] != null

    error_message = "Invalid CIDR in eks_private_subnets."
  }
}

variable "legacy_private_subnets" {
  type        = map(object({ az = string, cidr = string, nat = bool }))
  description = "Map of {subnet_name: {az=<az>, cidr=<cidr>, nat=<nat>}} for the private subnets for legacy non-EKS resources. nat is a boolean indicating whether the subnet should have a NAT gateway or not."

  validation {
    condition = [for subnet in var.legacy_private_subnets : cidrhost(subnet.cidr, 0)] != null

    error_message = "Invalid CIDR in legacy_private_subnets."
  }
}

// Kubernetes

variable "cluster_name" {
  type        = string
  default     = "govuk"
  description = "Name of the EKS cluster for this environment. Set to the cluster ID for ephemeral clusters."

  validation {
    condition = length(var.cluster_name) >= 1 && length(var.cluster_name) <= 100

    error_message = "Length of cluster_name must be between 1 and 100 characters."
  }
}

variable "cluster_log_retention_in_days" {
  type        = number
  description = "Number of days to retain CloudWatch logs for"
  default     = 731

  validation {
    condition = var.cluster_log_retention_in_days >= 1 && var.cluster_log_retention_in_days <= 3650

    error_message = "cluster_log_retention_in_days must be between 1 day and 10 years."
  }
}

variable "alert_slack_team_id" {
  description = "Slack Team ID for alerts"
  type        = string
  default     = "T8GT9416G"
}

variable "alert_slack_channel_id" {
  description = "Slack channel for alerts"
  type        = string
  default     = "C06KVNS8UU8" #govuk-platform-support
}
