resource "aws_security_group" "concourse_db" {
  name        = "${var.environment_name}-concourse-db"
  description = "SG covering what can ingress and egress for the Concourse database in ${var.environment_name} environment"
  vpc_id      = aws_vpc.vpc.id

  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = local.private_subnets
    description = "Allow ingress on 5432 from private subnets"
  }

  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    self        = true
    description = "Allow egress on 5432 to self; comms from things in same sg"
  }

  egress {
    from_port       = 443
    to_port         = 443
    protocol        = "tcp"
    security_groups = [aws_security_group.vpc_endpoints.id]
    description     = "Allow HTTPS egress to VPC endpoints"
  }

  egress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    self        = true
    description = "Allow ingress on 5432 from self; comms from things in same sg"
  }
}
