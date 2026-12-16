// Copyright (c) David Bond, Tailscale Inc, & Contributors
// SPDX-License-Identifier: MIT

package tailscale

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClient_ListServices(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	expected := []Service{
		{
			Name:        "svc:my-service",
			DisplayName: "My Service",
			Addrs:       []string{"100.64.0.1", "fd7a:115c:a1e0::1"},
			Comment:     "test service",
			Ports:       []string{"443"},
			Tags:        []string{"tag:web"},
		},
	}
	server.ResponseBody = serviceList{Services: expected}

	actual, err := client.Services().List(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, http.MethodGet, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/vip-services", server.Path)
	assert.Equal(t, expected, actual)
}

func TestClient_GetService(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	expected := &Service{
		Name:        "svc:my-service",
		DisplayName: "My Service",
		Addrs:       []string{"100.64.0.1", "fd7a:115c:a1e0::1"},
		Comment:     "test service",
		Ports:       []string{"443"},
		Tags:        []string{"tag:web"},
		ServiceType: "pam/postgresql",
		Config:      json.RawMessage(`{"postgresql":{"deployment":"standard"}}`),
	}
	server.ResponseBody = expected

	actual, err := client.Services().Get(context.Background(), "svc:my-service")
	assert.NoError(t, err)
	assert.Equal(t, http.MethodGet, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/vip-services/svc:my-service", server.Path)
	assert.Equal(t, expected, actual)
}

func TestClient_CreateService(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	svc := Service{
		Name:    "svc:my-service",
		Comment: "new service",
		Ports:   []string{"443"},
		Tags:    []string{"tag:web"},
	}

	err := client.Services().Create(context.Background(), svc)
	assert.NoError(t, err)
	assert.Equal(t, http.MethodPut, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/vip-services/svc:my-service", server.Path)

	var received Service
	err = json.Unmarshal(server.Body.Bytes(), &received)
	assert.NoError(t, err)
	assert.Equal(t, svc, received)
}

func TestClient_UpdateService(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	svc := Service{
		Name:    "svc:my-service-renamed",
		Comment: "updated service",
		Ports:   []string{"443"},
		Tags:    []string{"tag:web"},
	}

	err := client.Services().Update(context.Background(), "svc:my-service", svc)
	assert.NoError(t, err)
	assert.Equal(t, http.MethodPut, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/vip-services/svc:my-service", server.Path)

	var received Service
	err = json.Unmarshal(server.Body.Bytes(), &received)
	assert.NoError(t, err)
	assert.Equal(t, svc, received)
}

func TestClient_CreateOrUpdateService(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	svc := Service{
		Name:        "svc:my-service",
		DisplayName: "My Service",
		Comment:     "new service",
		Ports:       []string{"443"},
		Tags:        []string{"tag:web"},
		ServiceType: "pam/postgresql",
		Config:      json.RawMessage(`{"postgresql":{"deployment":"standard"}}`),
	}

	err := client.Services().CreateOrUpdate(context.Background(), svc)
	assert.NoError(t, err)
	assert.Equal(t, http.MethodPut, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/vip-services/svc:my-service", server.Path)

	var received Service
	err = json.Unmarshal(server.Body.Bytes(), &received)
	assert.NoError(t, err)
	assert.Equal(t, svc, received)
}

func TestClient_ServiceDeviceApproval(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK
	server.ResponseBody = ServiceDeviceApproval{Approved: true}

	got, err := client.Services().SetDeviceApproval(context.Background(), "svc:db", "nNode1", true)
	assert.NoError(t, err)
	assert.Equal(t, http.MethodPost, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/services/svc:db/device/nNode1/approved", server.Path)
	assert.JSONEq(t, `{"approved":true}`, server.Body.String())
	assert.True(t, got.Approved)

	got, err = client.Services().GetDeviceApproval(context.Background(), "svc:db", "nNode1")
	assert.NoError(t, err)
	assert.Equal(t, http.MethodGet, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/services/svc:db/device/nNode1/approved", server.Path)
	assert.True(t, got.Approved)
}

func TestClient_DeleteService(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	err := client.Services().Delete(context.Background(), "svc:my-service")
	assert.NoError(t, err)
	assert.Equal(t, http.MethodDelete, server.Method)
	assert.Equal(t, "/api/v2/tailnet/example.com/vip-services/svc:my-service", server.Path)
}

func TestClient_VIPServices_Deprecated(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusOK

	expected := []Service{
		{
			Name:  "svc:my-service",
			Addrs: []string{"100.64.0.1", "fd7a:115c:a1e0::1"},
		},
	}
	server.ResponseBody = serviceList{Services: expected}

	actual, err := client.VIPServices().List(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestClient_GetService_NotFound(t *testing.T) {
	t.Parallel()

	client, server := NewTestHarness(t)
	server.ResponseCode = http.StatusNotFound
	server.ResponseBody = APIError{Message: "not found"}

	_, err := client.Services().Get(context.Background(), "svc:nonexistent")
	assert.Error(t, err)
	assert.True(t, IsNotFound(err))
}
