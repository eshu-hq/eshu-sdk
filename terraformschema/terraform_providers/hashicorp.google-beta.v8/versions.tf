# Schema-extraction pin for hashicorp.google-beta.v8 (terraformschema bundle hashicorp.google-beta.v8.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    google-beta = {
      source  = "hashicorp/google-beta"
      version = "~> 8.0"
    }
  }
}
