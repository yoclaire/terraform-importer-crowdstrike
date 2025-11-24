// Copyright 2024 CrowdStrike Terraform Importer Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/generator"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/writer"
)

const version = "1.0.0"

var (
	clientID     string
	clientSecret string
	cloud        string
	memberCID    string
	resources    []string
	outputDir    string
)

var rootCmd = &cobra.Command{
	Use:   "terraform-importer-crowdstrike",
	Short: "Import CrowdStrike resources to Terraform configuration",
	Long: `A CLI tool to import existing CrowdStrike Falcon resources and generate Terraform configuration files.

Based on Terraformer architecture, specifically designed for the CrowdStrike Terraform Provider.`,
	Version: version,
}

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import CrowdStrike resources",
	Long:  `Import CrowdStrike resources from the Falcon API and generate Terraform configuration files.`,
	RunE:  runImport,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available resources",
	Long:  `List all available CrowdStrike resource types that can be imported.`,
	Run:   runList,
}

func init() {
	rootCmd.AddCommand(importCmd)
	rootCmd.AddCommand(listCmd)

	// Import command flags
	importCmd.Flags().StringVar(&clientID, "client-id", os.Getenv("FALCON_CLIENT_ID"), "CrowdStrike Client ID (or use FALCON_CLIENT_ID env var)")
	importCmd.Flags().StringVar(&clientSecret, "client-secret", os.Getenv("FALCON_CLIENT_SECRET"), "CrowdStrike Client Secret (or use FALCON_CLIENT_SECRET env var)")
	importCmd.Flags().StringVar(&cloud, "cloud", os.Getenv("FALCON_CLOUD"), "CrowdStrike Cloud (us-1, us-2, eu-1, us-gov-1, autodiscover)")
	importCmd.Flags().StringVar(&memberCID, "member-cid", os.Getenv("FALCON_MEMBER_CID"), "Member CID for MSSP scenarios")
	importCmd.Flags().StringSliceVarP(&resources, "resources", "r", []string{"*"}, "Resources to import (comma-separated or '*' for all)")
	importCmd.Flags().StringVarP(&outputDir, "output", "o", "./generated", "Output directory for generated files")

	importCmd.MarkFlagRequired("client-id")
	importCmd.MarkFlagRequired("client-secret")
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func runImport(cmd *cobra.Command, args []string) error {
	fmt.Printf("CrowdStrike Terraform Importer v%s\n\n", version)
	fmt.Printf("Importing CrowdStrike resources to %s\n", outputDir)

	// Validate credentials
	if clientID == "" {
		return fmt.Errorf("client-id is required (use --client-id flag or FALCON_CLIENT_ID environment variable)")
	}
	if clientSecret == "" {
		return fmt.Errorf("client-secret is required (use --client-secret flag or FALCON_CLIENT_SECRET environment variable)")
	}

	// Create Falcon client
	fmt.Println("Connecting to CrowdStrike Falcon API...")
	falconClient, err := client.NewFalconClient(client.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Cloud:        cloud,
		MemberCID:    memberCID,
	})
	if err != nil {
		return fmt.Errorf("failed to create Falcon client: %w", err)
	}
	fmt.Println("✓ Connected successfully\n")

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Get list of generators
	generators := generator.GetGenerators(falconClient, resources)

	if len(generators) == 0 {
		return fmt.Errorf("no valid resources specified. Use 'list' command to see available resources")
	}

	fmt.Printf("Importing %d resource types:\n", len(generators))

	// Sort generator names for consistent output
	generatorNames := make([]string, 0, len(generators))
	for name := range generators {
		generatorNames = append(generatorNames, name)
	}
	sort.Strings(generatorNames)

	// Run each generator
	allResources := make(map[string][]generator.Resource)
	totalResources := 0

	for _, name := range generatorNames {
		gen := generators[name]
		fmt.Printf("  - %s... ", name)
		resources, err := gen.Generate()
		if err != nil {
			fmt.Printf("⚠ failed: %v\n", err)
			continue
		}
		fmt.Printf("✓ found %d resources\n", len(resources))
		allResources[name] = resources
		totalResources += len(resources)
	}

	if totalResources == 0 {
		fmt.Println("\nNo resources found to import.")
		return nil
	}

	fmt.Printf("\nTotal resources discovered: %d\n", totalResources)

	// Write Terraform files
	fmt.Println("\nGenerating Terraform configuration files...")
	tfWriter := writer.NewTerraformWriter(outputDir)
	if err := tfWriter.Write(allResources); err != nil {
		return fmt.Errorf("failed to write Terraform files: %w", err)
	}

	fmt.Println("✓ Files generated successfully\n")
	fmt.Println("Generated files:")
	fmt.Printf("  - %s/provider.tf\n", outputDir)

	for _, name := range generatorNames {
		if len(allResources[name]) > 0 {
			fmt.Printf("  - %s/%s.tf (%d resources)\n", outputDir, name, len(allResources[name]))
		}
	}
	fmt.Printf("  - %s/import.sh (import script)\n", outputDir)

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("Import complete!")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\nNext steps:")
	fmt.Printf("  1. Review the generated files in: %s/\n", outputDir)
	fmt.Printf("  2. cd %s\n", outputDir)
	fmt.Println("  3. terraform init")
	fmt.Println("  4. Run the import script: ./import.sh")
	fmt.Println("  5. terraform plan")
	fmt.Println("\nNote: The import.sh script will import the resources into your Terraform state.")
	fmt.Println("      Make sure to review the generated .tf files before running terraform apply.")

	return nil
}

func runList(cmd *cobra.Command, args []string) {
	fmt.Println("Available CrowdStrike resources for import:\n")

	availableResources := generator.ListAvailableResources()
	sort.Strings(availableResources)

	for _, resource := range availableResources {
		fmt.Printf("  - %s\n", resource)
	}

	fmt.Println("\nUsage:")
	fmt.Println("  terraform-importer-crowdstrike import -r \"*\"                    # Import all resources")
	fmt.Println("  terraform-importer-crowdstrike import -r \"host_groups\"          # Import specific resource")
	fmt.Println("  terraform-importer-crowdstrike import -r \"host_groups,policies\" # Import multiple resources")
}
