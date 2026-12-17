locals {
  azs = slice(data.aws_availability_zones.this.names, 0, var.availability_zone_count)

  private_subnets = {
    for i, az in local.azs :
    az => cidrsubnet(var.network_cidr, 8, i + 1)
  }
  public_subnets = {
    for i, az in local.azs :
    az => cidrsubnet(var.network_cidr, 8, 128 + i)
  }

  tags = merge(var.tags, {
    "Application" = "shots"
    "ManagedBy"   = "opentofu"
  })
}
