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

	"github.com/crowdstrike/gofalcon/falcon/client/content_update_policies"
	"github.com/crowdstrike/gofalcon/falcon/models"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

type ContentUpdatePolicyGenerator struct {
	client *client.FalconClient
}

func NewContentUpdatePolicyGenerator(c *client.FalconClient) Generator {
	return &ContentUpdatePolicyGenerator{client: c}
}

func (g *ContentUpdatePolicyGenerator) Generate() ([]Resource, error) {
	// Query for all content update policies
	queryParams := content_update_policies.NewQueryCombinedContentUpdatePoliciesParams()
	queryResp, err := g.client.API.ContentUpdatePolicies.QueryCombinedContentUpdatePolicies(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query content update policies: %w", err)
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

func (g *ContentUpdatePolicyGenerator) convertToResource(policy *models.ContentUpdatePolicyV1) Resource {
	attrs := map[string]interface{}{
		"name":        stringPtr(policy.Name),
		"description": stringPtr(policy.Description),
		"enabled":     boolPtr(policy.Enabled),
	}

	return Resource{
		Type:       "crowdstrike_content_update_policy",
		Name:       sanitizeName(stringPtr(policy.Name)),
		ID:         stringPtr(policy.ID),
		Attributes: attrs,
	}
}
