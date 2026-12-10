resource "aws_security_group" "concourse_db" {
  name        = "${var.environment_name}-concourse-db"
  description = "SG covering what can ingress and egress for the Concourse database in ${var.environment_name} environment"
  vpc_id      = aws_vpc.vpc.id

  # private subnets to database on 5432
  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = local.subnets_config.private
  }
}

resource "aws_security_group" "secrets_manager_vpce" {
  name        = "${var.environment_name}-secrest-manager-vpce"
  description = "SG covering what can ingress to the secrets manager vpce in the ${var.environment_name} environment"
  vpc_id      = aws_vpc.vpc.id

  ingress {
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = local.subnets_config.private
  }
}
