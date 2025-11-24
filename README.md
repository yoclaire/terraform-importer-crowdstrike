# CrowdStrike Terraform Importer

A CLI tool to import existing CrowdStrike Falcon resources and generate Terraform configuration files.

Based on [Terraformer](https://github.com/GoogleCloudPlatform/terraformer) architecture, specifically designed to work with the [CrowdStrike Terraform Provider](https://registry.terraform.io/providers/CrowdStrike/crowdstrike/latest) (Protocol 6 compatible).

## Features

- 🚀 Import all CrowdStrike Falcon resources via API
- 📝 Generate proper Terraform `.tf` configuration files
- 🔄 Create import scripts for Terraform state management
- ✅ Compatible with CrowdStrike Provider v0.0.47+
- 🎯 Protocol 6 support (works with modern Terraform providers)
- 🛠️ Based on proven Terraformer architecture

## Supported Resources

### Currently Implemented (v1.0.0)

- **Host Groups** (`crowdstrike_host_group`) ✅
- **Prevention Policies** (`crowdstrike_prevention_policy_windows`, `crowdstrike_prevention_policy_mac`, `crowdstrike_prevention_policy_linux`) ✅
- **Sensor Update Policies** (`crowdstrike_sensor_update_policy`) ✅
- **Content Update Policies** (`crowdstrike_content_update_policy`) ✅

### Planned for Future Releases

- **Sensor Visibility Exclusions** (`crowdstrike_sensor_visibility_exclusion`)
- **FileVantage (FIM) Policies** (`crowdstrike_filevantage_policy`)
- **FileVantage Rule Groups** (`crowdstrike_filevantage_rule_group`)
- **IT Automation Tasks** (`crowdstrike_it_automation_task`)
- **IT Automation Task Groups** (`crowdstrike_it_automation_task_group`)
- **IT Automation Policies** (`crowdstrike_it_automation_policy`)
- **Cloud AWS Accounts** (`crowdstrike_cloud_aws_account`)
- **Cloud Azure Tenants** (`crowdstrike_cloud_azure_tenant`)
- **Cloud Security Custom Rules** (`crowdstrike_cloud_security_custom_rule`)
- **Cloud Compliance Frameworks** (`crowdstrike_cloud_compliance_custom_framework`)
- **Cloud Groups** (`crowdstrike_cloud_group`)

## Installation

### Prerequisites

- Go 1.24+ (for building from source)
- CrowdStrike Falcon API credentials
- Terraform 1.0+ installed locally

### Build from Source

```bash
git clone https://github.com/claireyoung/terraform-importer-crowdstrike.git
cd terraform-importer-crowdstrike
go build -o terraform-importer-crowdstrike
```

Or use the Makefile:

```bash
make build
```

## Usage

### 1. Set up API Credentials

Create API credentials in your CrowdStrike Falcon console:
- Go to **Support and resources** → **API clients & keys**
- Create a new API client with appropriate scopes (see [API Scopes](#api-scopes-required))

Set environment variables:

```bash
export FALCON_CLIENT_ID="your-client-id"
export FALCON_CLIENT_SECRET="your-client-secret"
export FALCON_CLOUD="us-1"  # Optional: us-1, us-2, eu-1, us-gov-1, autodiscover
```

### 2. List Available Resources

```bash
./terraform-importer-crowdstrike list
```

### 3. Import Resources

Import all resources:

```bash
./terraform-importer-crowdstrike import -r "*"
```

Import specific resources:

```bash
./terraform-importer-crowdstrike import -r "host_groups,prevention_policies"
```

Specify custom output directory:

```bash
./terraform-importer-crowdstrike import -r "*" -o ./my-crowdstrike-config
```

Use command-line flags instead of environment variables:

```bash
./terraform-importer-crowdstrike import \
  --client-id="your-client-id" \
  --client-secret="your-client-secret" \
  --cloud="us-1" \
  -r "*" \
  -o ./generated
```

### 4. Use the Generated Files

```bash
cd generated/

# Initialize Terraform
terraform init

# Import resources into Terraform state
./import.sh

# Review the plan
terraform plan

# No changes should be needed if import was successful
```

## API Scopes Required

Ensure your CrowdStrike API credentials have the following scopes:

| Resource Type | Required Scope |
|---------------|----------------|
| Host Groups | **Host groups**: Read |
| Prevention Policies | **Prevention policies**: Read |
| Sensor Update Policies | **Sensor update policies**: Read |
| Content Update Policies | **Content update policies**: Read |
| Sensor Visibility Exclusions | **Sensor visibility exclusions**: Read |
| FileVantage (FIM) | **FileVantage**: Read |
| IT Automation | **IT Automation**: Read & Write |
| Cloud Security | **Cloud security**: Read & Write |
| CSPM Registration | **CSPM registration**: Read & Write |

## Architecture

This tool is based on the [Terraformer](https://github.com/GoogleCloudPlatform/terraformer) architecture:

```
terraform-importer-crowdstrike/
├── cmd/                    # CLI commands
│   └── root.go            # Main command logic
├── internal/
│   ├── client/            # CrowdStrike API client wrapper
│   │   └── falcon.go
│   ├── generator/         # Resource generators (one per resource type)
│   │   ├── generator.go   # Base generator interface
│   │   ├── host_groups.go
│   │   ├── prevention_policies.go
│   │   └── ...
│   └── writer/            # Terraform file writers
│       └── terraform.go
└── main.go
```

### Key Differences from Terraformer

1. **Protocol 6 Support**: Uses modern Terraform plugin protocol
2. **CrowdStrike-Specific**: Optimized for CrowdStrike Falcon resources
3. **Simplified**: Focused on one provider, easier to maintain
4. **Direct SDK Usage**: Uses `gofalcon` SDK directly without Terraform provider dependencies

## Development

### Running Tests

```bash
make test
```

### Building

```bash
make build
```

### Adding a New Resource

1. Create a new generator in `internal/generator/`
2. Implement the `Generator` interface
3. Register it in `generator.go`'s `allGenerators` map
4. Update this README

## Troubleshooting

### Authentication Errors

```
failed to create Falcon client: authentication failed
```

**Solution**: Verify your API credentials and ensure they're not expired.

### Empty Resource Lists

```
found 0 resources
```

**Solution**: 
- Check API scopes - your credentials need appropriate read permissions
- Verify you have resources in your CrowdStrike environment
- Check cloud region - ensure `FALCON_CLOUD` matches your environment

### Import Script Errors

```
Error: resource not found
```

**Solution**: Run `terraform init` before running the import script.

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for details.

## Acknowledgments

- Based on [Terraformer](https://github.com/GoogleCloudPlatform/terraformer) by Google Cloud Platform
- Uses [gofalcon](https://github.com/crowdstrike/gofalcon) SDK by CrowdStrike
- Designed for [terraform-provider-crowdstrike](https://registry.terraform.io/providers/CrowdStrike/crowdstrike/latest)

## Support

For issues related to:
- **This tool**: Open an issue in this repository
- **CrowdStrike Provider**: See [terraform-provider-crowdstrike](https://github.com/crowdstrike/terraform-provider-crowdstrike)
- **CrowdStrike API**: Contact CrowdStrike Support

---

**Note**: This is an independent tool and is not officially maintained by CrowdStrike or the Terraformer project.

