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

	"github.com/crowdstrike/gofalcon/falcon/client/it_automation"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

// ITAutomationTaskGenerator handles IT automation task generation
type ITAutomationTaskGenerator struct {
	client *client.FalconClient
}

func NewITAutomationTaskGenerator(c *client.FalconClient) Generator {
	return &ITAutomationTaskGenerator{client: c}
}

func (g *ITAutomationTaskGenerator) Generate() ([]Resource, error) {
	// Search for all IT automation tasks
	searchParams := it_automation.NewITAutomationSearchTasksParams()
	searchResp, err := g.client.API.ItAutomation.ITAutomationSearchTasks(searchParams)
	if err != nil {
		return nil, fmt.Errorf("failed to search IT automation tasks: %w", err)
	}

	if len(searchResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Convert to Resource format - the API returns task IDs directly
	var resources []Resource
	for _, taskID := range searchResp.Payload.Resources {
		resources = append(resources, Resource{
			Type:       "crowdstrike_it_automation_task",
			Name:       sanitizeName(taskID),
			ID:         taskID,
			Attributes: map[string]interface{}{},
		})
	}

	return resources, nil
}

// ITAutomationTaskGroupGenerator handles IT automation task group generation
type ITAutomationTaskGroupGenerator struct {
	client *client.FalconClient
}

func NewITAutomationTaskGroupGenerator(c *client.FalconClient) Generator {
	return &ITAutomationTaskGroupGenerator{client: c}
}

func (g *ITAutomationTaskGroupGenerator) Generate() ([]Resource, error) {
	// Search for all IT automation task groups
	searchParams := it_automation.NewITAutomationSearchTaskGroupsParams()
	searchResp, err := g.client.API.ItAutomation.ITAutomationSearchTaskGroups(searchParams)
	if err != nil {
		return nil, fmt.Errorf("failed to search IT automation task groups: %w", err)
	}

	if len(searchResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Convert to Resource format - the API returns task group IDs directly
	var resources []Resource
	for _, groupID := range searchResp.Payload.Resources {
		resources = append(resources, Resource{
			Type:       "crowdstrike_it_automation_task_group",
			Name:       sanitizeName(groupID),
			ID:         groupID,
			Attributes: map[string]interface{}{},
		})
	}

	return resources, nil
}

// ITAutomationPolicyGenerator handles IT automation policy generation
type ITAutomationPolicyGenerator struct {
	client *client.FalconClient
}

func NewITAutomationPolicyGenerator(c *client.FalconClient) Generator {
	return &ITAutomationPolicyGenerator{client: c}
}

func (g *ITAutomationPolicyGenerator) Generate() ([]Resource, error) {
	// Query for all IT automation policy IDs
	queryParams := it_automation.NewITAutomationQueryPoliciesParams()
	queryResp, err := g.client.API.ItAutomation.ITAutomationQueryPolicies(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query IT automation policies: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information
	getParams := it_automation.NewITAutomationGetPoliciesParams()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.ItAutomation.ITAutomationGetPolicies(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get IT automation policies: %w", err)
	}

	// Convert to Resource format
	var resources []Resource
	for _, policy := range getResp.Payload.Resources {
		if policy.ID == nil {
			continue
		}

		attrs := map[string]interface{}{}
		if policy.Name != nil {
			attrs["name"] = *policy.Name
		}
		if policy.Description != nil {
			attrs["description"] = *policy.Description
		}
		// Note: Enabled field may not be available in this version of the API

		resources = append(resources, Resource{
			Type:       "crowdstrike_it_automation_policy",
			Name:       sanitizeName(stringPtr(policy.Name)),
			ID:         stringPtr(policy.ID),
			Attributes: attrs,
		})
	}

	return resources, nil
}
