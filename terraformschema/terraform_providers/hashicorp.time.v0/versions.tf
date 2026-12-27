# Schema-extraction pin for hashicorp.time.v0 (terraformschema bundle hashicorp.time.v0.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    time = {
      source  = "hashicorp/time"
      version = "~> 0.0"
    }
  }
}
