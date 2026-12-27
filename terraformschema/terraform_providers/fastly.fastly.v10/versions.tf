# Schema-extraction pin for fastly.fastly.v10 (terraformschema bundle fastly.fastly.v10.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    fastly = {
      source  = "fastly/fastly"
      version = "~> 10.0"
    }
  }
}
