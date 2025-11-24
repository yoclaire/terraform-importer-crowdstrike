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

package generator

import (
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

// Resource represents a Terraform resource to be generated
type Resource struct {
	Type       string                 // e.g., "crowdstrike_host_group"
	Name       string                 // Resource name in Terraform
	ID         string                 // Resource ID for import
	Attributes map[string]interface{} // Resource attributes
}

// Generator is the interface that all resource generators must implement
type Generator interface {
	Generate() ([]Resource, error)
}

// GeneratorFactory is a function that creates a new generator
type GeneratorFactory func(*client.FalconClient) Generator

// Registry of all available generators
var allGenerators = map[string]GeneratorFactory{
	"host_groups":             NewHostGroupGenerator,
	"prevention_policies":     NewPreventionPolicyGenerator,
	"sensor_update_policies":  NewSensorUpdatePolicyGenerator,
	"content_update_policies": NewContentUpdatePolicyGenerator,
	// TODO: Add more generators as they are implemented
	// "sensor_visibility_exclusions": NewSensorVisibilityExclusionGenerator,
	// "fim_policies":                 NewFIMPolicyGenerator,
	// "filevantage_rule_groups":      NewFilevantageRuleGroupGenerator,
	// "it_automation_tasks":          NewITAutomationTaskGenerator,
	// "it_automation_task_groups":    NewITAutomationTaskGroupGenerator,
	// "it_automation_policies":       NewITAutomationPolicyGenerator,
	// "cloud_aws_accounts":           NewCloudAWSAccountGenerator,
	// "cloud_azure_tenants":          NewCloudAzureTenantGenerator,
	// "cloud_security_custom_rules":  NewCloudSecurityCustomRuleGenerator,
	// "cloud_compliance_frameworks":  NewCloudComplianceFrameworkGenerator,
	// "cloud_groups":                 NewCloudGroupGenerator,
}

// GetGenerators returns a map of generators based on the requested resource names
func GetGenerators(falconClient *client.FalconClient, resourceNames []string) map[string]Generator {
	generators := make(map[string]Generator)

	// If "*" specified, include all
	if len(resourceNames) == 1 && resourceNames[0] == "*" {
		for name, factory := range allGenerators {
			generators[name] = factory(falconClient)
		}
		return generators
	}

	// Otherwise, only include specified resources
	for _, name := range resourceNames {
		if factory, ok := allGenerators[name]; ok {
			generators[name] = factory(falconClient)
		}
	}

	return generators
}

// ListAvailableResources returns a list of all available resource types
func ListAvailableResources() []string {
	resources := make([]string, 0, len(allGenerators))
	for name := range allGenerators {
		resources = append(resources, name)
	}
	return resources
}
