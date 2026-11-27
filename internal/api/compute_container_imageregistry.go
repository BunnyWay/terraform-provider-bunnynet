// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"io"
	"net/http"
	"strings"
)

type ComputeContainerImageregistry struct {
	Id          int64  `json:"id"`
	IsPublic    bool   `json:"isPublic"`
	DisplayName string `json:"displayName"`
	HostName    string `json:"hostName"`
	UserName    string `json:"userName"`
	Token       string `json:"-"`
	Type        string `json:"-"`
}

func (c *Client) CreateComputeContainerImageregistry(ctx context.Context, data ComputeContainerImageregistry) (ComputeContainerImageregistry, error) {
	values := map[string]interface{}{
		"displayName": data.DisplayName,
		"type":        data.Type,
		"passwordCredentials": map[string]string{
			"userName": data.UserName,
			"password": data.Token,
		},
	}

	if data.Type == "OCI" {
		values["hostName"] = data.HostName
	}

	body, err := json.Marshal(values)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	tflog.Debug(ctx, fmt.Sprintf("POST /mc/registries: %s", string(body)))

	resp, err := c.doRequest(ctx, http.MethodPost, "/mc/registries", body)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		err = extractMCErrorMessage(resp)
		if err != nil {
			return ComputeContainerImageregistry{}, err
		}

		return ComputeContainerImageregistry{}, errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	tflog.Debug(ctx, fmt.Sprintf("POST /mc/registries response: %s", string(bodyResp)))

	var result struct {
		Id int64 `json:"id"`
	}

	err = json.Unmarshal(bodyResp, &result)

	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	data.Id = result.Id

	return data, nil
}

func (c *Client) getAllComputeContainerImageregistries(ctx context.Context) ([]ComputeContainerImageregistry, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/mc/registries", nil)
	if err != nil {
		return nil, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err = extractMCErrorMessage(resp)
		if err != nil {
			return nil, err
		}
		return nil, errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// @TODO handle pagination once API supports it (see MC-1667)
	var result struct {
		Items []ComputeContainerImageregistry `json:"items"`
	}

	err = json.Unmarshal(bodyResp, &result)
	if err != nil {
		return nil, err
	}

	return result.Items, nil
}

func (c *Client) GetComputeContainerImageregistry(ctx context.Context, id int64) (ComputeContainerImageregistry, error) {
	result, err := c.getAllComputeContainerImageregistries(ctx)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	for _, item := range result {
		if id == item.Id {
			return item, nil
		}
	}

	return ComputeContainerImageregistry{}, ErrNotFound
}

func (c *Client) FindComputeContainerImageregistry(ctx context.Context, registry string, username string) (ComputeContainerImageregistry, error) {
	result, err := c.getAllComputeContainerImageregistries(ctx)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	if username == "" {
		registry = fmt.Sprintf("%s Public", registry)
	}

	for _, item := range result {
		if item.DisplayName != registry {
			continue
		}

		if item.UserName != username {
			continue
		}

		if item.IsPublic && strings.HasSuffix(item.DisplayName, " Public") {
			item.DisplayName = item.DisplayName[:len(item.DisplayName)-7]
		}

		return item, nil
	}

	return ComputeContainerImageregistry{}, errors.New("Could not find compute container imageregistry")
}

func (c *Client) UpdateComputeContainerImageregistry(ctx context.Context, data ComputeContainerImageregistry) (ComputeContainerImageregistry, error) {
	token := data.Token

	values := map[string]interface{}{
		"id":          data.Id,
		"displayName": data.DisplayName,
		"type":        data.Type,
		"passwordCredentials": map[string]string{
			"userName": data.UserName,
			"password": token,
		},
	}

	if data.Type == "OCI" {
		values["hostName"] = data.HostName
	}

	body, err := json.Marshal(values)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	tflog.Debug(ctx, fmt.Sprintf("PUT /mc/registries/%d: %s", data.Id, string(body)))

	resp, err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/mc/registries/%d", data.Id), body)
	if err != nil {
		return ComputeContainerImageregistry{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractMCErrorMessage(resp)
		if err != nil {
			return ComputeContainerImageregistry{}, err
		}

		return ComputeContainerImageregistry{}, fmt.Errorf("Error: HTTP Status: %s", resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	dataApiResult, err := c.GetComputeContainerImageregistry(ctx, data.Id)
	if err != nil {
		return dataApiResult, err
	}

	dataApiResult.Token = token

	return dataApiResult, nil
}

func (c *Client) DeleteComputeContainerImageregistry(ctx context.Context, id int64) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/mc/registries/%d", id), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err = extractMCErrorMessage(resp)
		if err != nil {
			return err
		}
		return errors.New(resp.Status)
	}

	return nil
}
