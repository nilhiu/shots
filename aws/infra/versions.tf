terraform {
  required_version = "~> 1.13"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 6.74"
    }
  }

  backend "s3" {
    key          = "infra/terraform.tfstate"
    region       = var.region
    use_lockfile = true
  }
}
