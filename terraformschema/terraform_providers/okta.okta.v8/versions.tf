# Schema-extraction pin for okta.okta.v8 (terraformschema bundle okta.okta.v8.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    okta = {
      source  = "okta/okta"
      version = "~> 8.0"
    }
  }
}
