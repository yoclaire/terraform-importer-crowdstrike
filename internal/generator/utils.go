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
	"regexp"
	"strings"
)

// sanitizeName converts a string into a valid Terraform resource name
func sanitizeName(name string) string {
	// Convert to lowercase
	result := strings.ToLower(name)

	// Replace spaces and special characters with underscores
	reg := regexp.MustCompile("[^a-z0-9_]")
	result = reg.ReplaceAllString(result, "_")

	// Remove consecutive underscores
	reg = regexp.MustCompile("_+")
	result = reg.ReplaceAllString(result, "_")

	// Remove leading/trailing underscores
	result = strings.Trim(result, "_")

	// Ensure it doesn't start with a number
	if len(result) > 0 && result[0] >= '0' && result[0] <= '9' {
		result = "r_" + result
	}

	// Ensure it's not empty
	if result == "" {
		result = "resource"
	}

	return result
}

// stringPtr safely dereferences a string pointer
func stringPtr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// boolPtr safely dereferences a bool pointer
func boolPtr(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}

// int64Ptr safely dereferences an int64 pointer
func int64Ptr(i *int64) int64 {
	if i == nil {
		return 0
	}
	return *i
}
