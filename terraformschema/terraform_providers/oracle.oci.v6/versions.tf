# Schema-extraction pin for oracle.oci.v6 (terraformschema bundle oracle.oci.v6.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    oci = {
      source  = "oracle/oci"
      version = "~> 6.0"
    }
  }
}
