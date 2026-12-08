variable "environment_name" {
  type        = string
  description = "Name of the environment being deployed"
}

variable "database_subnet_ids" {
  type        = list(string)
  description = "List of subnet ids into which the database should be deployed"

  validation {
    condition     = len(var.database_subnet_ids) >= 3
    error_message = "Exepecting at least 3 subnet ids; 1 per AZ"
  }
}

variable "database_security_group_ids" {
  type        = list(string)
  description = "List of security group ids which the database and associated Lambdas will use"

  validation {
    condition     = len(var.database_subnet_ids) >= 1
    error_message = "Exepecting at least 1 security group id"
  }
}
