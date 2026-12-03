// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package hcloud

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigPrepareSSHInterface(t *testing.T) {
	testCases := []struct {
		name    string
		config  map[string]any
		wantErr string
	}{
		{
			name: "public_ipv4",
			config: map[string]any{
				"ssh_interface": "public_ipv4",
			},
		},
		{
			name: "public_ipv6",
			config: map[string]any{
				"ssh_interface": "public_ipv6",
			},
		},
		{
			name: "private_ipv4",
			config: map[string]any{
				"ssh_interface": "private_ipv4",
				"networks":      []int64{12},
			},
		},
		{
			name: "public_ipv4 with public_ipv4_disabled",
			config: map[string]any{
				"ssh_interface":        "public_ipv4",
				"public_ipv4_disabled": true,
			},
			wantErr: "ssh_interface public_ipv4 cannot be used when public_ipv4_disabled is set",
		},
		{
			name: "public_ipv6 with public_ipv6_disabled",
			config: map[string]any{
				"ssh_interface":        "public_ipv6",
				"public_ipv6_disabled": true,
			},
			wantErr: "ssh_interface public_ipv6 cannot be used when public_ipv6_disabled is set",
		},
		{
			name: "private_ipv4 without networks",
			config: map[string]any{
				"ssh_interface": "private_ipv4",
			},
			wantErr: "ssh_interface private_ipv4 requires at least one network",
		},
		{
			name: "invalid",
			config: map[string]any{
				"ssh_interface": "public",
			},
			wantErr: "ssh_interface must be one of public_ipv4, public_ipv6, or private_ipv4",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			c := &Config{}
			baseConfig := map[string]any{
				"token":        "dummy-token",
				"image":        "debian-12",
				"location":     "nbg1",
				"server_type":  "cpx22",
				"ssh_username": "root",
			}
			maps.Copy(baseConfig, testCase.config)
			_, err := c.Prepare(baseConfig)

			if testCase.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), testCase.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
