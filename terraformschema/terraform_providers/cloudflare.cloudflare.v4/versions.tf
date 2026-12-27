# Schema-extraction pin for cloudflare.cloudflare.v4 (terraformschema bundle cloudflare.cloudflare.v4.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 4.0"
    }
  }
}
