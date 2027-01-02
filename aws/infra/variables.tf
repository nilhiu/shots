variable "region" {
  type        = string
  description = "AWS region to deploy resources to"
  default     = "eu-north-1"
}

variable "network_cidr" {
  type        = string
  description = "Network CIDR to use for the VPC"
  default     = "10.0.0.0/16"

  validation {
    condition = can(regex(
      "^(?:(?:25[0-5]|2[0-4]\\d|1\\d\\d|[1-9]?\\d)\\.){3}(?:25[0-5]|2[0-4]\\d|1\\d\\d|[1-9]?\\d)/(?:3[0-2]|[12]?\\d)$",
      var.network_cidr,
    ))
    error_message = "network_cidr must have a valid CIDR format (ex. 10.0.0.0/16)"
  }
}

variable "availability_zone_count" {
  type    = number
  default = 2
  validation {
    condition     = var.availability_zone_count >= 2 && var.availability_zone_count <= 6
    error_message = "Need at least 2 AZs, but less than or equal to 6"
  }
}

variable "image_tag" {
  type        = string
  description = "Image tag to use for the Shots container image"
  default     = "latest"
}

variable "rds_instance_class" {
  type        = string
  description = "Instance class to use for the RDS instance"
  default     = "db.t4g.micro"
}

variable "rds_allocated_storage_gb" {
  type        = number
  description = "Allocated storage for RDS in gibibytes"
  default     = 20
}

variable "tags" {
  type        = map(string)
  description = "Tags to add onto all resources in the module"
  default     = {}
}
