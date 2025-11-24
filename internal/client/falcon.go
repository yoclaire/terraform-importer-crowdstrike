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

package client

import (
	"context"
	"fmt"

	"github.com/crowdstrike/gofalcon/falcon"
	gofalcon "github.com/crowdstrike/gofalcon/falcon/client"
)

// Config holds the configuration for the Falcon API client
type Config struct {
	ClientID     string
	ClientSecret string
	Cloud        string
	MemberCID    string
}

// FalconClient wraps the CrowdStrike Falcon API client
type FalconClient struct {
	API    *gofalcon.CrowdStrikeAPISpecification
	Config Config
}

// NewFalconClient creates a new Falcon API client
func NewFalconClient(cfg Config) (*FalconClient, error) {
	// Create Falcon client
	apiConfig := falcon.ApiConfig{
		ClientId:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Context:      context.Background(),
	}

	// Set cloud if provided
	if cfg.Cloud != "" {
		apiConfig.Cloud = falcon.Cloud(cfg.Cloud)
	}

	// Set member CID for MSSP scenarios
	if cfg.MemberCID != "" {
		apiConfig.MemberCID = cfg.MemberCID
	}

	api, err := falcon.NewClient(&apiConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Falcon API client: %w", err)
	}

	return &FalconClient{
		API:    api,
		Config: cfg,
	}, nil
}
