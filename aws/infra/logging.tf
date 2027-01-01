resource "aws_cloudwatch_log_group" "shots" {
  name              = "/ecs/shots"
  retention_in_days = 7

  tags = local.tags
}
