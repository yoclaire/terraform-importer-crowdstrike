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

	"github.com/crowdstrike/gofalcon/falcon/client/sensor_visibility_exclusions"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

type SensorVisibilityExclusionGenerator struct {
	client *client.FalconClient
}

func NewSensorVisibilityExclusionGenerator(c *client.FalconClient) Generator {
	return &SensorVisibilityExclusionGenerator{client: c}
}

func (g *SensorVisibilityExclusionGenerator) Generate() ([]Resource, error) {
	// Query for all sensor visibility exclusion IDs
	queryParams := sensor_visibility_exclusions.NewQuerySensorVisibilityExclusionsV1Params()
	queryResp, err := g.client.API.SensorVisibilityExclusions.QuerySensorVisibilityExclusionsV1(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query sensor visibility exclusions: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information
	getParams := sensor_visibility_exclusions.NewGetSensorVisibilityExclusionsV1Params()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.SensorVisibilityExclusions.GetSensorVisibilityExclusionsV1(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get sensor visibility exclusions: %w", err)
	}

	// Convert to Resource format
	var resources []Resource
	for _, exclusion := range getResp.Payload.Resources {
		if exclusion.ID == nil {
			continue
		}

		attrs := map[string]interface{}{}
		if exclusion.Value != nil {
			attrs["value"] = *exclusion.Value
		}
		// Note: Comment field may not be available in this version of the API

		resources = append(resources, Resource{
			Type:       "crowdstrike_sensor_visibility_exclusion",
			Name:       sanitizeName(stringPtr(exclusion.ID)),
			ID:         stringPtr(exclusion.ID),
			Attributes: attrs,
		})
	}

	return resources, nil
}
