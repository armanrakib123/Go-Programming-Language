terraform {
  required_version = ">= 1.6.0"
}

variable "environment" {
  type    = string
  default = "prod"
}

output "service_name" {
  value = "go-faang-api-${var.environment}"
}
