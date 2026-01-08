variable "project_id" {
  type = string
}

variable "region" {
  type = string
  default = "us-east1"
}

variable "artifact_repo_id" {
  type = string
  default = "containers"
}

variable "service_name" {
  type = string
  default = "crud-api-go"
}

variable "image" {
  type = string
}

variable "allow_unauthenticated" {
  type = bool
  default = true
}