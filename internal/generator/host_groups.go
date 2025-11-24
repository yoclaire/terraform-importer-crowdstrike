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

	"github.com/crowdstrike/gofalcon/falcon/client/host_group"
	"github.com/crowdstrike/gofalcon/falcon/models"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

type HostGroupGenerator struct {
	client *client.FalconClient
}

func NewHostGroupGenerator(c *client.FalconClient) Generator {
	return &HostGroupGenerator{client: c}
}

func (g *HostGroupGenerator) Generate() ([]Resource, error) {
	// Query for all host group IDs
	queryParams := host_group.NewQueryHostGroupsParams()
	queryResp, err := g.client.API.HostGroup.QueryHostGroups(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query host groups: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information for each host group
	getParams := host_group.NewGetHostGroupsParams()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.HostGroup.GetHostGroups(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get host groups: %w", err)
	}

	// Convert to Resource format
	var resources []Resource
	for _, hg := range getResp.Payload.Resources {
		resources = append(resources, g.convertToResource(hg))
	}

	return resources, nil
}

func (g *HostGroupGenerator) convertToResource(hg *models.HostGroupsHostGroupV1) Resource {
	attrs := map[string]interface{}{
		"name":        stringPtr(hg.Name),
		"description": stringPtr(hg.Description),
		"group_type":  hg.GroupType, // This is already a string, not a pointer
	}

	if hg.AssignmentRule != "" {
		attrs["assignment_rule"] = hg.AssignmentRule
	}

	return Resource{
		Type:       "crowdstrike_host_group",
		Name:       sanitizeName(stringPtr(hg.Name)),
		ID:         stringPtr(hg.ID),
		Attributes: attrs,
	}
}
