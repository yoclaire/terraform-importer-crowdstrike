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

	"github.com/crowdstrike/gofalcon/falcon/client/sensor_update_policies"
	"github.com/crowdstrike/gofalcon/falcon/models"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

type SensorUpdatePolicyGenerator struct {
	client *client.FalconClient
}

func NewSensorUpdatePolicyGenerator(c *client.FalconClient) Generator {
	return &SensorUpdatePolicyGenerator{client: c}
}

func (g *SensorUpdatePolicyGenerator) Generate() ([]Resource, error) {
	// Query for all sensor update policies
	queryParams := sensor_update_policies.NewQueryCombinedSensorUpdatePoliciesParams()
	queryResp, err := g.client.API.SensorUpdatePolicies.QueryCombinedSensorUpdatePolicies(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query sensor update policies: %w", err)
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

func (g *SensorUpdatePolicyGenerator) convertToResource(policy *models.SensorUpdatePolicyV1) Resource {
	attrs := map[string]interface{}{
		"name":        stringPtr(policy.Name),
		"description": stringPtr(policy.Description),
		"enabled":     boolPtr(policy.Enabled),
	}

	// Add settings if available
	if policy.Settings != nil {
		if policy.Settings.Build != nil {
			attrs["build"] = stringPtr(policy.Settings.Build)
		}
	}

	return Resource{
		Type:       "crowdstrike_sensor_update_policy",
		Name:       sanitizeName(stringPtr(policy.Name)),
		ID:         stringPtr(policy.ID),
		Attributes: attrs,
	}
}
