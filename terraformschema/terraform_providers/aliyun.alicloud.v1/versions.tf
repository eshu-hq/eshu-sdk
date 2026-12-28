# Schema-extraction pin for aliyun.alicloud.v1 (terraformschema bundle aliyun.alicloud.v1.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    alicloud = {
      source  = "aliyun/alicloud"
      version = "~> 1.0"
    }
  }
}
