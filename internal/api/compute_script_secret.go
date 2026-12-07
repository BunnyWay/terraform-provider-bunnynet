// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"io"
	"net/http"
)

type ComputeScriptSecret struct {
	Id       int64  `json:"Id,omitempty"`
	ScriptId int64  `json:"-"`
	Name     string `json:"Name"`
	Value    string `json:"Secret,omitempty"`
}

func (c *Client) GetComputeScriptSecretByName(ctx context.Context, scriptId int64, name string) (ComputeScriptSecret, error) {
	var data ComputeScriptSecret

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/compute/script/%d/secrets", scriptId), nil)
	if err != nil {
		return data, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return data, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err = extractErrorMessage(resp)
		if err != nil {
			return data, err
		}

		return data, errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	var result struct {
		Secrets []ComputeScriptSecret `json:"Secrets"`
	}

	err = json.Unmarshal(bodyResp, &result)
	if err != nil {
		return data, err
	}

	for _, secret := range result.Secrets {
		if secret.Name == name {
			secret.ScriptId = scriptId
			return secret, nil
		}
	}

	return data, errors.New("secret not found")
}

func (c *Client) CreateComputeScriptSecret(ctx context.Context, dataApi ComputeScriptSecret) (ComputeScriptSecret, error) {
	scriptId := dataApi.ScriptId

	dataApiResult, err := c.createComputeScriptSecret(ctx, scriptId, dataApi)
	if err != nil {
		return dataApi, err
	}

	return c.GetComputeScriptSecretByName(ctx, scriptId, dataApiResult.Name)
}

func (c *Client) createComputeScriptSecret(ctx context.Context, scriptId int64, dataApi ComputeScriptSecret) (ComputeScriptSecret, error) {
	var dataApiResult ComputeScriptSecret

	body, err := json.Marshal(dataApi)
	if err != nil {
		return dataApiResult, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/compute/script/%d/secrets", scriptId), body)
	if err != nil {
		return dataApiResult, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return dataApiResult, err
		}

		return dataApiResult, errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return dataApiResult, err
	}

	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return dataApiResult, err
	}

	return dataApiResult, nil
}

func (c *Client) UpdateComputeScriptSecret(ctx context.Context, dataApi ComputeScriptSecret) (ComputeScriptSecret, error) {
	scriptId := dataApi.ScriptId

	err := c.updateComputeScriptSecret(ctx, scriptId, dataApi)
	if err != nil {
		return dataApi, err
	}

	return c.GetComputeScriptSecretByName(ctx, scriptId, dataApi.Name)
}

func (c *Client) updateComputeScriptSecret(ctx context.Context, scriptId int64, dataApi ComputeScriptSecret) error {
	dataApi.Id = 0

	body, err := json.Marshal(dataApi)
	if err != nil {
		return err
	}

	resp, err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/compute/script/%d/secrets", scriptId), body)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New(resp.Status)
	}

	return nil
}

func (c *Client) DeleteComputeScriptSecret(ctx context.Context, scriptId int64, id int64) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/compute/script/%d/secrets/%d", scriptId, id), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusNoContent {
		err = extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New(resp.Status)
	}

	return nil
}
