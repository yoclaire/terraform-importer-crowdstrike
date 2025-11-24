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

	"github.com/crowdstrike/gofalcon/falcon/client/cloud_policies"
	"github.com/crowdstrike/gofalcon/falcon/client/cloud_security"
	"github.com/crowdstrike/gofalcon/falcon/client/cspm_registration"
	"github.com/yoclaire/terraform-importer-crowdstrike/internal/client"
)

// CloudAWSAccountGenerator handles AWS account registration generation
type CloudAWSAccountGenerator struct {
	client *client.FalconClient
}

func NewCloudAWSAccountGenerator(c *client.FalconClient) Generator {
	return &CloudAWSAccountGenerator{client: c}
}

func (g *CloudAWSAccountGenerator) Generate() ([]Resource, error) {
	// Get AWS accounts - this API returns the full response in one call
	getParams := cspm_registration.NewGetCSPMAwsAccountParams()
	getResp, _, err := g.client.API.CspmRegistration.GetCSPMAwsAccount(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get AWS accounts: %w", err)
	}

	if len(getResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Convert to Resource format
	var resources []Resource
	for _, account := range getResp.Payload.Resources {
		if account.AccountID == "" {
			continue
		}

		attrs := map[string]interface{}{
			"account_id": account.AccountID,
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_cloud_aws_account",
			Name:       sanitizeName(account.AccountID),
			ID:         account.AccountID,
			Attributes: attrs,
		})
	}

	return resources, nil
}

// CloudAzureTenantGenerator handles Azure tenant registration generation
type CloudAzureTenantGenerator struct {
	client *client.FalconClient
}

func NewCloudAzureTenantGenerator(c *client.FalconClient) Generator {
	return &CloudAzureTenantGenerator{client: c}
}

func (g *CloudAzureTenantGenerator) Generate() ([]Resource, error) {
	// Get Azure tenants - this API returns the full response in one call
	getParams := cspm_registration.NewGetCSPMAzureAccountParams()
	getResp, _, err := g.client.API.CspmRegistration.GetCSPMAzureAccount(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get Azure tenants: %w", err)
	}

	if len(getResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Convert to Resource format
	var resources []Resource
	for _, tenant := range getResp.Payload.Resources {
		if tenant.TenantID == "" {
			continue
		}

		attrs := map[string]interface{}{
			"tenant_id": tenant.TenantID,
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_cloud_azure_tenant",
			Name:       sanitizeName(tenant.TenantID),
			ID:         tenant.TenantID,
			Attributes: attrs,
		})
	}

	return resources, nil
}

// CloudSecurityCustomRuleGenerator handles cloud security custom rule generation
type CloudSecurityCustomRuleGenerator struct {
	client *client.FalconClient
}

func NewCloudSecurityCustomRuleGenerator(c *client.FalconClient) Generator {
	return &CloudSecurityCustomRuleGenerator{client: c}
}

func (g *CloudSecurityCustomRuleGenerator) Generate() ([]Resource, error) {
	// Query for custom rule IDs
	queryParams := cloud_policies.NewQueryRuleParams()
	queryResp, err := g.client.API.CloudPolicies.QueryRule(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query cloud security custom rules: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed rule information
	getParams := cloud_policies.NewGetRuleParams()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.CloudPolicies.GetRule(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get cloud security custom rules: %w", err)
	}

	// Convert to Resource format
	var resources []Resource
	for _, rule := range getResp.Payload.Resources {
		// UUID is a pointer to string
		if rule.UUID == nil || *rule.UUID == "" {
			continue
		}

		attrs := map[string]interface{}{}
		if rule.Name != nil {
			attrs["name"] = *rule.Name
		}
		if rule.Description != nil {
			attrs["description"] = *rule.Description
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_cloud_security_custom_rule",
			Name:       sanitizeName(stringPtr(rule.Name)),
			ID:         *rule.UUID,
			Attributes: attrs,
		})
	}

	return resources, nil
}

// CloudComplianceFrameworkGenerator handles cloud compliance framework generation
type CloudComplianceFrameworkGenerator struct {
	client *client.FalconClient
}

func NewCloudComplianceFrameworkGenerator(c *client.FalconClient) Generator {
	return &CloudComplianceFrameworkGenerator{client: c}
}

func (g *CloudComplianceFrameworkGenerator) Generate() ([]Resource, error) {
	// Query for compliance framework IDs
	queryParams := cloud_policies.NewQueryComplianceFrameworksParams()
	queryResp, err := g.client.API.CloudPolicies.QueryComplianceFrameworks(queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to query compliance frameworks: %w", err)
	}

	if len(queryResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information
	getParams := cloud_policies.NewGetComplianceFrameworksParams()
	getParams.Ids = queryResp.Payload.Resources
	getResp, err := g.client.API.CloudPolicies.GetComplianceFrameworks(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get compliance frameworks: %w", err)
	}

	// Convert to Resource format
	var resources []Resource
	for _, framework := range getResp.Payload.Resources {
		// UUID is a string field, not a pointer
		if framework.UUID == "" {
			continue
		}

		attrs := map[string]interface{}{}
		if framework.Name != nil {
			attrs["name"] = *framework.Name
		}
		// Description is a string, not a pointer
		if framework.Description != "" {
			attrs["description"] = framework.Description
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_cloud_compliance_custom_framework",
			Name:       sanitizeName(stringPtr(framework.Name)),
			ID:         framework.UUID,
			Attributes: attrs,
		})
	}

	return resources, nil
}

// CloudGroupGenerator handles cloud group generation
type CloudGroupGenerator struct {
	client *client.FalconClient
}

func NewCloudGroupGenerator(c *client.FalconClient) Generator {
	return &CloudGroupGenerator{client: c}
}

func (g *CloudGroupGenerator) Generate() ([]Resource, error) {
	// List cloud group IDs
	listIDsParams := cloud_security.NewListCloudGroupIDsExternalParams()
	listIDsResp, err := g.client.API.CloudSecurity.ListCloudGroupIDsExternal(listIDsParams)
	if err != nil {
		return nil, fmt.Errorf("failed to list cloud group IDs: %w", err)
	}

	if len(listIDsResp.Payload.Resources) == 0 {
		return []Resource{}, nil
	}

	// Get detailed information
	getParams := cloud_security.NewListCloudGroupsByIDExternalParams()
	getParams.Ids = listIDsResp.Payload.Resources
	getResp, err := g.client.API.CloudSecurity.ListCloudGroupsByIDExternal(getParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get cloud groups: %w", err)
	}

	// Convert to Resource format
	var resources []Resource
	for _, group := range getResp.Payload.Resources {
		if group.ID == "" {
			continue
		}

		attrs := map[string]interface{}{}
		// Name and Description are strings, not pointers
		if group.Name != "" {
			attrs["name"] = group.Name
		}
		if group.Description != "" {
			attrs["description"] = group.Description
		}

		resources = append(resources, Resource{
			Type:       "crowdstrike_cloud_group",
			Name:       sanitizeName(group.Name),
			ID:         group.ID,
			Attributes: attrs,
		})
	}

	return resources, nil
}
