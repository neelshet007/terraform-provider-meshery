# terraform-provider-meshery

Terraform provider for managing Meshery resources via the Meshery Server REST API.

## Usage

```hcl
terraform {
  required_providers {
    meshery = {
      source = "meshery/meshery"
    }
  }
}

provider "meshery" {
  endpoint = "http://localhost:9081" # or MESHERY_SERVER_URL
  # token  = "..."                 # or MESHERY_TOKEN
}

resource "meshery_environment" "staging" {
  org_id      = "00000000-0000-0000-0000-000000000000"
  name        = "staging"
  description = "Staging environment"
}

resource "meshery_workspace" "platform" {
  org_id      = "00000000-0000-0000-0000-000000000000"
  name        = "platform"
  description = "Platform team workspace"
}
```

## Development

```sh
go mod tidy
go test ./...
go build -o terraform-provider-meshery .
```
