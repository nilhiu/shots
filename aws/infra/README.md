# AWS Infra

OpenTofu stack that deploys Shots on AWS using ECS Fargate behind a Network Load
Balancer. State is stored in S3 (`infra/terraform.tfstate`) with S3 lockfiles
enabled.

## Prerequisites

- [`../bootstrap`](../bootstrap) applied (creates the state bucket and the
  `ShotsEcsTaskBoundary` IAM policy)
- [OpenTofu](https://opentofu.org/) `~> 1.13`
- AWS credentials (local or via the GitHub Actions OIDC role)

## Resources

- **Networking** (`network.tf`): VPC (`10.0.0.0/16` by default), public and
  private subnets across `availability_zone_count` AZs (default `2`), internet
  gateway, and public route table.
- **Load Balancing** (`nlb.tf`): Internet-facing NLB on TCP port `80` forwarding
  to port `8080`, with HTTP health checks on `/api/v1/health`.
- **Compute** (`ecs.tf`): ECS Fargate cluster (`shots-cluster`) and service
  running `ghcr.io/nilhiu/shots:<image_tag>` (`256` CPU / `512` MB, 1 task) with
  a scoped execution role and deployment circuit breaker rollback.
- **Logging** (`logging.tf`): CloudWatch log group (`ecs/shots`, with 7-day
  retention) attached to the Shots ECS task definition.

## Usage

Run from `aws/infra` (or pass `-chdir=aws/infra`):

```sh
tofu init -backend-config="bucket=<tfstate_bucket_name>"
tofu apply -var="image_tag=latest"
```

Check the deployed service:

```sh
curl -i "http://$(tofu output -raw nlb_dns_name)/api/v1/health"
```

Tear down:

```sh
tofu destroy
```

## Inputs

| Name | Description | Default | Required |
| :--- | :--- | :--- | :--- |
| `region` | AWS region | `"eu-north-1"` | No |
| `network_cidr` | VPC CIDR block | `"10.0.0.0/16"` | No |
| `availability_zone_count` | Number of availability zones (`2` to `6`) | `2` | No |
| `image_tag` | Container image tag for `ghcr.io/nilhiu/shots` | `"latest"` | No |
| `tags` | Extra tags for all resources | `{}` | No |

## Outputs

| Name | Description |
| :--- | :--- |
| `vpc_id` | VPC ID |
| `vpc_arn` | VPC ARN |
| `public_subnet_ids` | Map of AZ to public subnet ID |
| `private_subnet_ids` | Map of AZ to private subnet ID |
| `nlb_dns_name` | Network Load Balancer DNS name |
