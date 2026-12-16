// Copyright (c) David Bond, Tailscale Inc, & Contributors
// SPDX-License-Identifier: MIT

package tailscale

import (
	"context"
	"encoding/json"
	"net/http"
)

// ServicesResource provides access to https://tailscale.com/api#tag/services.
type ServicesResource struct {
	*Client
}

// Service is a Tailscale service with a stable virtual IP address.
type Service struct {
	Name        string            `json:"name,omitempty"`
	DisplayName string            `json:"displayName,omitempty"`
	Addrs       []string          `json:"addrs,omitempty"`
	Comment     string            `json:"comment,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Ports       []string          `json:"ports,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	ServiceType string            `json:"serviceType,omitempty"`
	Config      json.RawMessage   `json:"config,omitempty"`
}

type serviceList struct {
	Services []Service `json:"vipServices"`
}

// List lists every [Service] in the tailnet.
func (sr *ServicesResource) List(ctx context.Context) ([]Service, error) {
	req, err := sr.buildRequest(ctx, http.MethodGet, sr.buildTailnetURL("vip-services"))
	if err != nil {
		return nil, err
	}

	resp, err := body[serviceList](sr, req)
	if err != nil {
		return nil, err
	}
	return resp.Services, nil
}

// Get retrieves a specific [Service] by name.
func (sr *ServicesResource) Get(ctx context.Context, name string) (*Service, error) {
	req, err := sr.buildRequest(ctx, http.MethodGet, sr.buildTailnetURL("vip-services", name))
	if err != nil {
		return nil, err
	}

	return body[Service](sr, req)
}

// Create creates a new [Service].
func (sr *ServicesResource) Create(ctx context.Context, svc Service) error {
	req, err := sr.buildRequest(ctx, http.MethodPut, sr.buildTailnetURL("vip-services", svc.Name), requestBody(svc))
	if err != nil {
		return err
	}

	return sr.do(req, nil)
}

// Update updates an existing [Service] identified by name. The name parameter
// is the current name of the service and is used to build the request URL.
// If svc.Name differs from name, the service will be renamed, preserving its
// assigned VIPs.
func (sr *ServicesResource) Update(ctx context.Context, name string, svc Service) error {
	req, err := sr.buildRequest(ctx, http.MethodPut, sr.buildTailnetURL("vip-services", name), requestBody(svc))
	if err != nil {
		return err
	}

	return sr.do(req, nil)
}

// CreateOrUpdate creates or updates a [Service].
// Deprecated: use [ServicesResource.Create] or [ServicesResource.Update] instead.
func (sr *ServicesResource) CreateOrUpdate(ctx context.Context, svc Service) error {
	return sr.Create(ctx, svc)
}

// Delete deletes a specific [Service].
func (sr *ServicesResource) Delete(ctx context.Context, name string) error {
	req, err := sr.buildRequest(ctx, http.MethodDelete, sr.buildTailnetURL("vip-services", name))
	if err != nil {
		return err
	}

	return sr.do(req, nil)
}

// ServiceDeviceApproval is the approval status of a [Service] on a device.
type ServiceDeviceApproval struct {
	Approved     bool `json:"approved"`
	AutoApproved bool `json:"autoApproved"`
}

// GetDeviceApproval retrieves the approval status of a [Service] on a device.
func (sr *ServicesResource) GetDeviceApproval(ctx context.Context, name, deviceID string) (*ServiceDeviceApproval, error) {
	req, err := sr.buildRequest(ctx, http.MethodGet, sr.buildTailnetURL("services", name, "device", deviceID, "approved"))
	if err != nil {
		return nil, err
	}

	return body[ServiceDeviceApproval](sr, req)
}

// SetDeviceApproval approves or revokes a [Service] on a device.
func (sr *ServicesResource) SetDeviceApproval(ctx context.Context, name, deviceID string, approved bool) (*ServiceDeviceApproval, error) {
	req, err := sr.buildRequest(ctx, http.MethodPost, sr.buildTailnetURL("services", name, "device", deviceID, "approved"), requestBody(map[string]bool{"approved": approved}))
	if err != nil {
		return nil, err
	}

	return body[ServiceDeviceApproval](sr, req)
}

// VIPService is an alias for [Service].
// Deprecated: use [Service] instead.
type VIPService = Service

// VIPServicesResource is an alias for [ServicesResource].
// Deprecated: use [ServicesResource] instead.
type VIPServicesResource = ServicesResource
