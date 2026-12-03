// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package hcloud

import (
	"net/http"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/stretchr/testify/assert"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/mockutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
)

func TestStepCreateServer(t *testing.T) {
	RunStepTestCases(t, []StepTestCase{
		{
			Name: "happy",
			Step: &stepCreateServer{},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "POST", Path: "/servers",
					Want: func(t *testing.T, req *http.Request) {
						payload := decodeJSONBody(t, req.Body, &schema.ServerCreateRequest{})
						assert.Equal(t, "dummy-server", payload.Name)
						assert.Equal(t, int64(114690387), payload.Image.ID)
						assert.Equal(t, "nbg1", payload.Location)
						assert.Equal(t, "cpx22", payload.ServerType.Name)
						assert.True(t, payload.PublicNet.EnableIPv4)
						assert.True(t, payload.PublicNet.EnableIPv6)
						assert.Nil(t, payload.Networks)
					},
					Status: 201,
					JSONRaw: `{
						"server": { "id": 8, "name": "dummy-server", "public_net": { "ipv4": { "ip": "1.2.3.4" }}},
						"action": { "id": 3, "status": "running" }
					}`,
				},
				{
					Method: "GET", Path: "/actions?id=3&page=1&sort=status&sort=id",
					Status: 200,
					JSONRaw: `{
						"actions": [
							{ "id": 3, "status": "success" }
						],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
				{
					Method: "GET", Path: "/firewalls/actions?page=1&per_page=50&status=running",
					Status: 200,
					JSONRaw: `{
						"actions": [],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
			},
			WantStepAction: multistep.ActionContinue,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				serverID, ok := state.Get(StateServerID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), serverID)

				instanceID, ok := state.Get(StateInstanceID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), instanceID)

				serverIP, ok := state.Get(StateServerIP).(string)
				assert.True(t, ok)
				assert.Equal(t, "1.2.3.4", serverIP)
			},
		},
		{
			Name: "happy with firewall and public ipv6 communicator",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.Firewalls = []string{"allow-ssh"}
				c.SSHInterface = "public_ipv6"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/firewalls?name=allow-ssh",
					Status: 200,
					JSONRaw: `{
						"firewalls": [{ "id": 986532, "name": "allow-ssh" }]
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "POST", Path: "/servers",
					Want: func(t *testing.T, req *http.Request) {
						payload := decodeJSONBody(t, req.Body, &schema.ServerCreateRequest{})
						assert.Equal(t, "dummy-server", payload.Name)
						assert.Equal(t, int64(114690387), payload.Image.ID)
						assert.Equal(t, "nbg1", payload.Location)
						assert.Equal(t, "cpx22", payload.ServerType.Name)
						assert.Equal(t, int64(986532), payload.Firewalls[0].Firewall)
					},
					Status: 201,
					JSONRaw: `{
						"server": { "id": 8, "name": "dummy-server", "public_net": { "ipv4": { "ip": "127.0.0.1" }, "ipv6": { "ip": "2a01:4f8:1c19:1403::/64" }}},
						"action": { "id": 3, "status": "running" }
					}`,
				},
				{
					Method: "GET", Path: "/actions?id=3&page=1&sort=status&sort=id",
					Status: 200,
					JSONRaw: `{
						"actions": [
							{ "id": 3, "status": "success" }
						],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
				{
					Method: "GET", Path: "/firewalls/actions?page=1&per_page=50&status=running",
					Status: 200,
					JSONRaw: `{
						"actions": [],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
			},
			WantStepAction: multistep.ActionContinue,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				err, ok := state.Get(StateError).(error)
				assert.False(t, ok)
				assert.NoError(t, err)

				serverID, ok := state.Get(StateServerID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), serverID)

				instanceID, ok := state.Get(StateInstanceID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), instanceID)

				serverIP, ok := state.Get(StateServerIP).(string)
				assert.True(t, ok)
				assert.Equal(t, "2a01:4f8:1c19:1403::1", serverIP)
			},
		},
		{
			Name: "happy with network",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.Networks = []int64{12}
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "POST", Path: "/servers",
					Want: func(t *testing.T, req *http.Request) {
						payload := decodeJSONBody(t, req.Body, &schema.ServerCreateRequest{})
						assert.Equal(t, "dummy-server", payload.Name)
						assert.Equal(t, int64(114690387), payload.Image.ID)
						assert.Equal(t, "nbg1", payload.Location)
						assert.Equal(t, "cpx22", payload.ServerType.Name)
						assert.Equal(t, []int64{12}, payload.Networks)
					},
					Status: 201,
					JSONRaw: `{
						"server": { "id": 8, "name": "dummy-server", "public_net": { "ipv4": { "ip": "1.2.3.4" }}},
						"action": { "id": 3, "status": "running" }
					}`,
				},
				{
					Method: "GET", Path: "/actions?id=3&page=1&sort=status&sort=id",
					Status: 200,
					JSONRaw: `{
						"actions": [
							{ "id": 3, "status": "success" }
						],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
				{
					Method: "GET", Path: "/firewalls/actions?page=1&per_page=50&status=running",
					Status: 200,
					JSONRaw: `{
						"actions": [],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
			},

			WantStepAction: multistep.ActionContinue,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				serverID, ok := state.Get(StateServerID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), serverID)

				instanceID, ok := state.Get(StateInstanceID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), instanceID)

				serverIP, ok := state.Get(StateServerIP).(string)
				assert.True(t, ok)
				assert.Equal(t, "1.2.3.4", serverIP)
			},
		},
		{
			Name: "happy with public ipv4 and ipv6 names",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.PublicIPv4 = "permanent-packer-ipv4"
				c.PublicIPv6 = "permanent-packer-ipv6"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=permanent-packer-ipv4",
					Status: 200,
					JSONRaw: `{
						"primary_ips": [
							{
								"name": "permanent-packer-ipv4",
								"id": 1,
								"ip": "127.0.0.1",
								"type": "ipv4"
							}
						]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=permanent-packer-ipv6",
					Status: 200,
					JSONRaw: `{
						"primary_ips": [
							{
								"name": "permanent-packer-ipv6",
								"id": 2,
								"ip": "::1",
								"type": "ipv6"
							}
						]
					}`,
				},
				{
					Method: "POST", Path: "/servers",
					Want: func(t *testing.T, req *http.Request) {
						payload := decodeJSONBody(t, req.Body, &schema.ServerCreateRequest{})
						assert.Equal(t, "dummy-server", payload.Name)
						assert.Equal(t, int64(114690387), payload.Image.ID)
						assert.Equal(t, "nbg1", payload.Location)
						assert.Equal(t, "cpx22", payload.ServerType.Name)
						assert.Nil(t, payload.Networks)
						assert.NotNil(t, payload.PublicNet)
						assert.Equal(t, int64(1), payload.PublicNet.IPv4ID)
						assert.Equal(t, int64(2), payload.PublicNet.IPv6ID)
					},
					Status: 201,
					JSONRaw: `{
						"server": { "id": 8, "name": "dummy-server", "public_net": { "ipv4": { "ip": "127.0.0.1" }, "ipv6": { "ip": "::1" }}},
						"action": { "id": 3, "status": "running" }
					}`,
				},
				{
					Method: "GET", Path: "/actions?id=3&page=1&sort=status&sort=id",
					Status: 200,
					JSONRaw: `{
						"actions": [
							{ "id": 3, "status": "success" }
						],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
				{
					Method: "GET", Path: "/firewalls/actions?page=1&per_page=50&status=running",
					Status: 200,
					JSONRaw: `{
						"actions": [],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
			},
			WantStepAction: multistep.ActionContinue,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				serverID, ok := state.Get(StateServerID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), serverID)

				instanceID, ok := state.Get(StateInstanceID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), instanceID)

				serverIP, ok := state.Get(StateServerIP).(string)
				assert.True(t, ok)
				assert.Equal(t, "127.0.0.1", serverIP)
			},
		},
		{
			Name: "happy with public ipv4 and ipv6 addresses",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.PublicIPv4 = "127.0.0.1"
				c.PublicIPv6 = "::1"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
				{
					Method: "GET", Path: "/primary_ips?ip=127.0.0.1",
					Status: 200,
					JSONRaw: `{
						"primary_ips": [
							{
								"id": 1,
								"ip": "127.0.0.1",
								"type": "ipv4"
							}
						]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=%3A%3A1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
				{
					Method: "GET", Path: "/primary_ips?ip=%3A%3A1",
					Status: 200,
					JSONRaw: `{
						"primary_ips": [
							{
								"id": 2,
								"ip": "::1",
								"type": "ipv6"
							}
						]
					}`,
				},
				{
					Method: "POST", Path: "/servers",
					Want: func(t *testing.T, req *http.Request) {
						payload := decodeJSONBody(t, req.Body, &schema.ServerCreateRequest{})
						assert.Equal(t, "dummy-server", payload.Name)
						assert.Equal(t, int64(114690387), payload.Image.ID)
						assert.Equal(t, "nbg1", payload.Location)
						assert.Equal(t, "cpx22", payload.ServerType.Name)
						assert.Nil(t, payload.Networks)
						assert.NotNil(t, payload.PublicNet)
						assert.Equal(t, int64(1), payload.PublicNet.IPv4ID)
						assert.Equal(t, int64(2), payload.PublicNet.IPv6ID)
					},
					Status: 201,
					JSONRaw: `{
						"server": { "id": 8, "name": "dummy-server", "public_net": { "ipv4": { "ip": "127.0.0.1" }, "ipv6": { "ip": "::1" }}},
						"action": { "id": 3, "status": "running" }
					}`,
				},
				{
					Method: "GET", Path: "/actions?id=3&page=1&sort=status&sort=id",
					Status: 200,
					JSONRaw: `{
						"actions": [
							{ "id": 3, "status": "success" }
						],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
				{
					Method: "GET", Path: "/firewalls/actions?page=1&per_page=50&status=running",
					Status: 200,
					JSONRaw: `{
						"actions": [],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
			},
			WantStepAction: multistep.ActionContinue,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				serverID, ok := state.Get(StateServerID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), serverID)

				instanceID, ok := state.Get(StateInstanceID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), instanceID)

				serverIP, ok := state.Get(StateServerIP).(string)
				assert.True(t, ok)
				assert.Equal(t, "127.0.0.1", serverIP)
			},
		},
		{
			Name: "happy with deprecated image",
			Step: &stepCreateServer{},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
				state.Put(StateUI, &packersdk.MockUi{})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ 
							"id": 114690387,
							"name": "debian-12",
							"description": "Debian 12",
							"architecture": "x86",
							"deprecation": {
								"announced": "2026-01-02T10:00:00Z",
								"unavailable_after": "2099-04-02T10:00:00Z"
							}
						}]
					}`,
				},
				{
					Method: "POST", Path: "/servers",
					Want: func(t *testing.T, req *http.Request) {
						payload := decodeJSONBody(t, req.Body, &schema.ServerCreateRequest{})
						assert.Equal(t, "dummy-server", payload.Name)
						assert.Equal(t, int64(114690387), payload.Image.ID)
						assert.Equal(t, "nbg1", payload.Location)
						assert.Equal(t, "cpx22", payload.ServerType.Name)
						assert.True(t, payload.PublicNet.EnableIPv4)
						assert.True(t, payload.PublicNet.EnableIPv6)
						assert.Nil(t, payload.Networks)
					},
					Status: 201,
					JSONRaw: `{
						"server": { "id": 8, "name": "dummy-server", "public_net": { "ipv4": { "ip": "1.2.3.4" }}},
						"action": { "id": 3, "status": "running" }
					}`,
				},
				{
					Method: "GET", Path: "/actions?id=3&page=1&sort=status&sort=id",
					Status: 200,
					JSONRaw: `{
						"actions": [
							{ "id": 3, "status": "success" }
						],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
				{
					Method: "GET", Path: "/firewalls/actions?page=1&per_page=50&status=running",
					Status: 200,
					JSONRaw: `{
						"actions": [],
						"meta": { "pagination": { "page": 1 }}
					}`,
				},
			},
			WantStepAction: multistep.ActionContinue,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				serverID, ok := state.Get(StateServerID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), serverID)

				instanceID, ok := state.Get(StateInstanceID).(int64)
				assert.True(t, ok)
				assert.Equal(t, int64(8), instanceID)

				serverIP, ok := state.Get(StateServerIP).(string)
				assert.True(t, ok)
				assert.Equal(t, "1.2.3.4", serverIP)

				ui, ok := state.Get(StateUI).(*packersdk.MockUi)
				assert.True(t, ok)
				assert.True(t, ui.ErrorCalled)
				assert.NotEmpty(t, ui.ErrorMessage, "ui error message should not be empty")
				assert.Contains(t, ui.ErrorMessage, "debian-12", "ui error should contain the image name")
			},
		},
		{
			Name: "fail to get for primary ip by address",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.PublicIPv4 = "127.0.0.1"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
				{
					Method: "GET", Path: "/primary_ips?ip=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
			},
			WantStepAction: multistep.ActionHalt,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				err, ok := state.Get(StateError).(error)
				assert.True(t, ok)
				assert.Error(t, err)
				assert.Regexp(t, "Could not find primary ip .*", err.Error())
			},
		},
		{
			Name: "fail to search for primary ip by address",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.PublicIPv4 = "127.0.0.1"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
				{
					Method: "GET", Path: "/primary_ips?ip=127.0.0.1",
					Status: 500,
				},
			},
			WantStepAction: multistep.ActionHalt,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				err, ok := state.Get(StateError).(error)
				assert.True(t, ok)
				assert.Error(t, err)
				assert.Regexp(t, "Could not fetch primary ip .*", err.Error())
			},
		},
		{
			Name: "fail to get for primary ipv4 by address",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.PublicIPv4 = "127.0.0.1"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
				{
					Method: "GET", Path: "/primary_ips?ip=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
			},
			WantStepAction: multistep.ActionHalt,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				err, ok := state.Get(StateError).(error)
				assert.True(t, ok)
				assert.Error(t, err)
				assert.Regexp(t, "Could not find primary ip .*", err.Error())
			},
		},
		{
			Name: "fail to search for primary ipv4 by address",
			Step: &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {
				c.PublicIPv4 = "127.0.0.1"
			},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": [{ "id": 114690387, "name": "debian-12", "description": "Debian 12", "architecture": "x86" }]
					}`,
				},
				{
					Method: "GET", Path: "/primary_ips?name=127.0.0.1",
					Status:  200,
					JSONRaw: `{ "primary_ips": [] }`,
				},
				{
					Method: "GET", Path: "/primary_ips?ip=127.0.0.1",
					Status: 500,
				},
			},
			WantStepAction: multistep.ActionHalt,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				err, ok := state.Get(StateError).(error)
				assert.True(t, ok)
				assert.Error(t, err)
				assert.Regexp(t, "Could not fetch primary ip .*", err.Error())
			},
		},
		{
			Name:            "fail to get image",
			Step:            &stepCreateServer{},
			SetupConfigFunc: func(c *Config) {},
			SetupStateFunc: func(state multistep.StateBag) {
				state.Put(StateSSHKeyID, int64(1))
				state.Put(StateServerType, &hcloud.ServerType{ID: 109, Name: "cpx22", Architecture: "x86"})
			},
			WantRequests: []mockutil.Request{
				{
					Method: "GET", Path: "/ssh_keys/1",
					Status: 200,
					JSONRaw: `{
						"ssh_key": { "id": 1 }
					}`,
				},
				{
					Method: "GET", Path: "/images?architecture=x86&include_deprecated=true&name=debian-12",
					Status: 200,
					JSONRaw: `{
						"images": []
					}`,
				},
			},
			WantStepAction: multistep.ActionHalt,
			WantStateFunc: func(t *testing.T, state multistep.StateBag) {
				err, ok := state.Get(StateError).(error)
				assert.True(t, ok)
				assert.Error(t, err)
				assert.EqualError(t, err, "Could not find image")
			},
		},
	})
}

func TestFirstAvailableIP(t *testing.T) {
	server := &hcloud.Server{
		PublicNet: hcloud.ServerPublicNetFromSchema(schema.ServerPublicNet{
			IPv4: schema.ServerPublicNetIPv4{ID: 1, IP: "1.2.3.4"},
			IPv6: schema.ServerPublicNetIPv6{ID: 2, IP: "2a01:4f8:1c19:1403::/64"},
		}),
		PrivateNet: []hcloud.ServerPrivateNet{
			hcloud.ServerPrivateNetFromSchema(schema.ServerPrivateNet{Network: 3, IP: "10.0.0.1"}),
		},
	}
	testCases := []struct {
		name   string
		server *hcloud.Server
		want   string
	}{
		{
			name:   "empty",
			server: &hcloud.Server{},
			want:   "",
		},
		{
			name:   "public_ipv4",
			server: server,
			want:   "1.2.3.4",
		},
		{
			name: "public_ipv6",
			server: &hcloud.Server{
				PublicNet: hcloud.ServerPublicNetFromSchema(schema.ServerPublicNet{
					IPv6: schema.ServerPublicNetIPv6{ID: 2, IP: "2a01:4f8:1c19:1403::/64"},
				}),
				PrivateNet: []hcloud.ServerPrivateNet{
					hcloud.ServerPrivateNetFromSchema(schema.ServerPrivateNet{Network: 3, IP: "10.0.0.1"}),
				},
			},
			want: "2a01:4f8:1c19:1403::1",
		},
		{
			name: "private_ipv4",
			server: &hcloud.Server{
				PrivateNet: []hcloud.ServerPrivateNet{
					hcloud.ServerPrivateNetFromSchema(schema.ServerPrivateNet{Network: 3, IP: "10.0.0.1"}),
				},
			},
			want: "10.0.0.1",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := firstAvailableIP(testCase.server)
			assert.Equal(t, testCase.want, result)
		})
	}
}

func TestSelectedServerIP(t *testing.T) {
	server := &hcloud.Server{
		PublicNet: hcloud.ServerPublicNetFromSchema(schema.ServerPublicNet{
			IPv4: schema.ServerPublicNetIPv4{ID: 1, IP: "1.2.3.4"},
			IPv6: schema.ServerPublicNetIPv6{ID: 2, IP: "2a01:4f8:1c19:1403::/64"},
		}),
		PrivateNet: []hcloud.ServerPrivateNet{
			hcloud.ServerPrivateNetFromSchema(schema.ServerPrivateNet{Network: 3, IP: "10.0.0.1"}),
		},
	}
	testCases := []struct {
		name         string
		server       *hcloud.Server
		sshInterface string
		want         string
	}{
		{
			name:         "default",
			server:       server,
			sshInterface: "",
			want:         "1.2.3.4",
		},
		{
			name:         "public_ipv4",
			server:       server,
			sshInterface: "public_ipv4",
			want:         "1.2.3.4",
		},
		{
			name:         "public_ipv6",
			server:       server,
			sshInterface: "public_ipv6",
			want:         "2a01:4f8:1c19:1403::1",
		},
		{
			name:         "private_ipv4",
			server:       server,
			sshInterface: "private_ipv4",
			want:         "10.0.0.1",
		},
		{
			name:         "missing selected ip",
			server:       &hcloud.Server{},
			sshInterface: "private_ipv4",
			want:         "",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, selectedServerIP(testCase.server, testCase.sshInterface))
		})
	}
}
