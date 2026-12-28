# Schema-extraction pin for hashicorp.kubernetes.v3 (terraformschema bundle hashicorp.kubernetes.v3.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 3.0"
    }
  }
}
