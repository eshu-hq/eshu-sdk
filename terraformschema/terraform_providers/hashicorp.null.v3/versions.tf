# Schema-extraction pin for hashicorp.null.v3 (terraformschema bundle hashicorp.null.v3.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    null = {
      source  = "hashicorp/null"
      version = "~> 3.0"
    }
  }
}
