# Quick Start Guide - CrowdStrike Terraform Importer

## Installation

### 1. Build from Source

```bash
cd ~/Development/terraform-importer-crowdstrike
make build
```

This creates the `terraform-importer-crowdstrike` binary in the current directory.

## Setup

### 2. Get CrowdStrike API Credentials

1. Log into your CrowdStrike Falcon console
2. Navigate to **Support and resources** → **API clients & keys**
3. Click **Add new API client**
4. Give it a name: `terraform-importer`
5. Select the following scopes:
   - **Host groups**: Read
   - **Prevention policies**: Read
   - **Sensor update policies**: Read
   - **Content update policies**: Read
6. Click **Add**
7. **Save the Client ID and Client Secret** (you won't see the secret again!)

### 3. Set Environment Variables

```bash
export FALCON_CLIENT_ID="your-client-id-here"
export FALCON_CLIENT_SECRET="your-secret-here"
export FALCON_CLOUD="us-1"  # or us-2, eu-1, us-gov-1, autodiscover
```

**Tip**: Add these to your `~/.zshrc` or `~/.bashrc` for persistence:

```bash
echo 'export FALCON_CLIENT_ID="your-client-id"' >> ~/.zshrc
echo 'export FALCON_CLIENT_SECRET="your-secret"' >> ~/.zshrc
echo 'export FALCON_CLOUD="us-1"' >> ~/.zshrc
source ~/.zshrc
```

## Usage

### See Available Resources

```bash
./terraform-importer-crowdstrike list
```

Output:
```
Available CrowdStrike resources for import:
  - content_update_policies
  - host_groups
  - prevention_policies
  - sensor_update_policies
```

### Import All Resources

```bash
./terraform-importer-crowdstrike import -r "*"
```

This will:
1. Connect to CrowdStrike API
2. Query all resources
3. Generate Terraform files in `./generated/`
4. Create an import script

### Import Specific Resources

```bash
./terraform-importer-crowdstrike import -r "host_groups,prevention_policies"
```

### Custom Output Directory

```bash
./terraform-importer-crowdstrike import -r "*" -o ./my-crowdstrike-terraform
```

### Using Command-Line Flags (instead of env vars)

```bash
./terraform-importer-crowdstrike import \
  --client-id="abc123..." \
  --client-secret="xyz789..." \
  --cloud="us-1" \
  -r "*" \
  -o ./generated
```

## Working with Generated Files

### 1. Review the Generated Files

```bash
cd generated/
ls -la
```

You should see:
- `provider.tf` - Terraform provider configuration
- `host_groups.tf` - Your host group resources
- `prevention_policies.tf` - Your prevention policy resources
- `sensor_update_policies.tf` - Your sensor update policy resources
- `content_update_policies.tf` - Your content update policy resources
- `import.sh` - Script to import resources into Terraform state

### 2. Initialize Terraform

```bash
terraform init
```

This downloads the CrowdStrike provider.

### 3. Import Resources into State

The `import.sh` script contains commands like:

```bash
terraform import 'crowdstrike_host_group.production_servers' 'abc123...'
terraform import 'crowdstrike_host_group.development_servers' 'def456...'
# ... more imports
```

Run it:

```bash
chmod +x import.sh
./import.sh
```

This imports all your existing CrowdStrike resources into Terraform's state file.

### 4. Verify the Import

```bash
terraform plan
```

If everything was imported correctly, you should see:
```
No changes. Your infrastructure matches the configuration.
```

If you see changes, review the generated `.tf` files and adjust as needed.

### 5. Manage with Terraform

Now you can manage your CrowdStrike resources with Terraform!

```bash
# Make changes to .tf files
vim host_groups.tf

# Preview changes
terraform plan

# Apply changes
terraform apply
```

## Example Workflow

```bash
# 1. Build the tool
cd ~/Development/terraform-importer-crowdstrike
make build

# 2. Set credentials
export FALCON_CLIENT_ID="your-id"
export FALCON_CLIENT_SECRET="your-secret"
export FALCON_CLOUD="us-1"

# 3. Import resources
./terraform-importer-crowdstrike import -r "*" -o ~/crowdstrike-terraform

# 4. Initialize Terraform
cd ~/crowdstrike-terraform
terraform init

# 5. Import into state
./import.sh

# 6. Verify
terraform plan

# 7. Version control
git init
git add .
git commit -m "Initial import of CrowdStrike resources"
```

## Troubleshooting

### Error: "client-id is required"

Make sure you've set the environment variables or pass them as flags:

```bash
export FALCON_CLIENT_ID="your-id"
export FALCON_CLIENT_SECRET="your-secret"
```

### Error: "failed to create Falcon client"

Check your credentials and cloud region:
- Verify your Client ID and Secret are correct
- Ensure FALCON_CLOUD matches your environment (us-1, us-2, eu-1, etc.)
- Check that your API client hasn't expired

### Error: "found 0 resources"

This could mean:
- You don't have any resources of that type in CrowdStrike
- Your API credentials don't have the required scopes
- You're connected to the wrong cloud region

### No changes after import

✅ This is good! It means the import was successful and your Terraform configuration matches your infrastructure.

## Next Steps

1. **Review Generated Code**: Check the `.tf` files and ensure they match your expectations
2. **Add to Version Control**: Commit the generated files to Git
3. **Set Up CI/CD**: Integrate with your Terraform workflow
4. **Expand**: Import additional resource types as they become available

## Getting Help

- Check the [README.md](README.md) for detailed documentation
- Review the [SUMMARY.md](SUMMARY.md) for architecture details
- Open an issue for bugs or feature requests

## Advanced Usage

### Import Only Specific IDs

Edit the tool to add filter support, or manually edit generated files after import.

### Multiple Environments

Run separate imports for each environment:

```bash
# Production
export FALCON_CLIENT_ID="prod-id"
./terraform-importer-crowdstrike import -r "*" -o ./terraform/prod

# Staging
export FALCON_CLIENT_ID="staging-id"
./terraform-importer-crowdstrike import -r "*" -o ./terraform/staging
```

### CI/CD Integration

```yaml
# Example GitHub Actions workflow
- name: Import CrowdStrike Resources
  run: |
    ./terraform-importer-crowdstrike import -r "*"
    cd generated/
    terraform init
    terraform plan
```

---

Happy Terraforming! 🚀

