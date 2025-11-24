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
	"fmt"

	"github.com/crowdstrike/gofalcon/falcon/client/prevention_policies"
	"github.com/crowdstrike/gofalcon/falcon/models"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

type PreventionPolicyGenerator struct {
	client *client.FalconClient
}

func NewPreventionPolicyGenerator(c *client.FalconClient) Generator {
	return &PreventionPolicyGenerator{client: c}
}

func (g *PreventionPolicyGenerator) Generate() ([]Resource, error) {
	// Query for all prevention policies
	queryParams := prevention_policies.NewQueryCombinedPreventionPoliciesParams()
	queryResp, err := g.client.API.PreventionPolicies.QueryCombinedPreventionPolicies(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query prevention policies: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Convert to Resource format
	var resources []Resource
	for _, policy := range queryResp.Payload.Resources {
		resources = append(resources, g.convertToResource(policy))
	}

	return resources, nil
}

func (g *PreventionPolicyGenerator) convertToResource(policy *models.PreventionPolicyV1) Resource {
	// Determine the resource type based on platform
	resourceType := "crowdstrike_prevention_policy_windows"
	platform := stringPtr(policy.PlatformName)

	switch platform {
	case "Mac":
		resourceType = "crowdstrike_prevention_policy_mac"
	case "Linux":
		resourceType = "crowdstrike_prevention_policy_linux"
	}

	attrs := map[string]interface{}{
		"name":        stringPtr(policy.Name),
		"description": stringPtr(policy.Description),
		"enabled":     boolPtr(policy.Enabled),
	}

	// Add prevention settings if available
	if policy.PreventionSettings != nil {
		// Note: Prevention settings are complex nested structures
		// You may need to add more detailed conversion here
	}

	return Resource{
		Type:       resourceType,
		Name:       sanitizeName(stringPtr(policy.Name)),
		ID:         stringPtr(policy.ID),
		Attributes: attrs,
	}
}
