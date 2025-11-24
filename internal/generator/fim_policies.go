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

	"github.com/crowdstrike/gofalcon/falcon/client/filevantage"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

// FIMPolicyGenerator handles Filevantage (FIM) policy generation
type FIMPolicyGenerator struct {
	client *client.FalconClient
}

func NewFIMPolicyGenerator(c *client.FalconClient) Generator {
	return &FIMPolicyGenerator{client: c}
}

func (g *FIMPolicyGenerator) Generate() ([]Resource, error) {
	// Query for all FIM policy IDs
	queryParams := filevantage.NewQueryPoliciesParams()
	queryResp, err := g.client.API.Filevantage.QueryPolicies(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query FIM policies: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information
	getParams := filevantage.NewGetPoliciesParams()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.Filevantage.GetPolicies(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get FIM policies: %w", err)
	}

	// Convert to Resource format - simple version using just IDs
	var resources []Resource
	for _, policy := range getResp.Payload.Resources {
		if policy.ID == nil {
			continue
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_filevantage_policy",
			Name:       sanitizeName(*policy.ID),
			ID:         *policy.ID,
			Attributes: map[string]interface{}{},
		})
	}

	return resources, nil
}

// FilevantageRuleGroupGenerator handles Filevantage rule group generation
type FilevantageRuleGroupGenerator struct {
	client *client.FalconClient
}

func NewFilevantageRuleGroupGenerator(c *client.FalconClient) Generator {
	return &FilevantageRuleGroupGenerator{client: c}
}

func (g *FilevantageRuleGroupGenerator) Generate() ([]Resource, error) {
	// Query for all rule group IDs
	queryParams := filevantage.NewQueryRuleGroupsParams()
	queryResp, err := g.client.API.Filevantage.QueryRuleGroups(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query Filevantage rule groups: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information
	getParams := filevantage.NewGetRuleGroupsParams()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.Filevantage.GetRuleGroups(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get Filevantage rule groups: %w", err)
	}

	// Convert to Resource format - simple version using just IDs
	var resources []Resource
	for _, ruleGroup := range getResp.Payload.Resources {
		if ruleGroup.ID == nil {
			continue
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_filevantage_rule_group",
			Name:       sanitizeName(*ruleGroup.ID),
			ID:         *ruleGroup.ID,
			Attributes: map[string]interface{}{},
		})
	}

	return resources, nil
}
