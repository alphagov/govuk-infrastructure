variable "environment_name" {
  type        = string
  description = "Name of the environment being deployed"
}

variable "database_subnet_ids" {
  type        = list(string)
  description = "List of subnet ids into which the database should be deployed"

  validation {
    condition     = length(var.database_subnet_ids) >= 3
    error_message = "Expecting at least 3 subnet ids; 1 per AZ"
  }
}

variable "vpc_id" {
  type        = string
  description = "ID of the VPC where the secret rotation lambda will be deployed"
}

variable "database_security_group_ids" {
  type        = list(string)
  description = "List of security group ids which the database and associated Lambdas will use"

  validation {
    condition     = length(var.database_security_group_ids) >= 1
    error_message = "Expecting at least 1 security group id"
  }
}
