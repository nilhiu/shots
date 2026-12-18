output "github_actions_role_arn" {
  description = "ARN of the IAM role for GitHub Actions to assume"
  value       = aws_iam_role.github_actions.arn
}

output "ecs_task_boundary_arn" {
  description = "ARN of the permissions boundary policy for the ECS task execution role"
  value       = aws_iam_policy.ecs_task_boundary.arn
}

output "github_oidc_provider_arn" {
  description = "ARN of the GitHub Actions OIDC provider"
  value       = aws_iam_openid_connect_provider.github.arn
}

output "tfstate_bucket_name" {
  description = "Name of the S3 bucket for OpenTofu state"
  value       = aws_s3_bucket.tfstate.bucket
}
