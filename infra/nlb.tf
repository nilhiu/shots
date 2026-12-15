resource "aws_security_group" "nlb_sg" {
  name        = "ecs-nlb-sg"
  description = "Allow inbound HTTP traffic and egress to ECS for NLB"
  vpc_id      = aws_vpc.this.id

  tags = local.tags
}

resource "aws_vpc_security_group_ingress_rule" "nlb_sg_allow_http" {
  security_group_id = aws_security_group.nlb_sg.id

  cidr_ipv4   = "0.0.0.0/0"
  from_port   = 80
  ip_protocol = "tcp"
  to_port     = 80

  tags = local.tags
}

resource "aws_vpc_security_group_egress_rule" "nlb_sg_to_ecs" {
  security_group_id            = aws_security_group.nlb_sg.id
  referenced_security_group_id = aws_security_group.ecs_sg.id

  from_port   = 8080
  ip_protocol = "tcp"
  to_port     = 8080

  tags = local.tags
}

resource "aws_lb" "nlb" {
  name               = "shots-nlb"
  internal           = false
  load_balancer_type = "network"
  subnets            = values(aws_subnet.public)[*].id
  security_groups    = [aws_security_group.nlb_sg.id]

  enable_cross_zone_load_balancing = true

  tags = local.tags
}

resource "aws_lb_target_group" "ecs_tg" {
  name                 = "shots-nlb-tg"
  port                 = 8080
  protocol             = "TCP"
  vpc_id               = aws_vpc.this.id
  target_type          = "ip"
  deregistration_delay = 30

  health_check {
    protocol            = "HTTP"
    path                = "/api/v1/health"
    port                = 8080
    interval            = 10
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 2
  }

  tags = local.tags
}

resource "aws_lb_listener" "tcp_80" {
  load_balancer_arn = aws_lb.nlb.arn
  port              = 80
  protocol          = "TCP"

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.ecs_tg.arn
  }

  tags = local.tags
}
