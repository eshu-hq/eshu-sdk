# Schema-extraction pin for hashicorp.kubernetes.v2 (terraformschema bundle hashicorp.kubernetes.v2.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.0"
    }
  }
}
