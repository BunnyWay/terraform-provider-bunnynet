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

type ComputeScriptVariable struct {
	Id           int64  `json:"Id,omitempty"`
	ScriptId     int64  `json:"-"`
	Name         string `json:"Name"`
	Required     bool   `json:"Required"`
	DefaultValue string `json:"DefaultValue"`
}

func (c *Client) GetComputeScriptVariableByName(ctx context.Context, scriptId int64, name string) (ComputeScriptVariable, error) {
	var data ComputeScriptVariable

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/compute/script/%d", scriptId), nil)
	if err != nil {
		return data, err
	}

	defer utils.Drain(resp.Body)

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

	var scriptData struct {
		EdgeScriptVariables []ComputeScriptVariable `json:"EdgeScriptVariables"`
	}

	err = json.Unmarshal(bodyResp, &scriptData)
	if err != nil {
		return data, err
	}

	for _, variable := range scriptData.EdgeScriptVariables {
		if variable.Name == name {
			variable.ScriptId = scriptId
			return variable, nil
		}
	}

	return data, errors.New("variable not found")
}

func (c *Client) GetComputeScriptVariable(ctx context.Context, scriptId int64, id int64) (ComputeScriptVariable, error) {
	var data ComputeScriptVariable

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/compute/script/%d/variables/%d", scriptId, id), nil)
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

	err = json.Unmarshal(bodyResp, &data)
	if err != nil {
		return data, err
	}

	data.ScriptId = scriptId

	return data, nil
}

func (c *Client) CreateComputeScriptVariable(ctx context.Context, dataApi ComputeScriptVariable) (ComputeScriptVariable, error) {
	scriptId := dataApi.ScriptId

	dataApiResult, err := c.createComputeScriptVariable(ctx, scriptId, dataApi)
	if err != nil {
		return dataApi, err
	}

	return c.GetComputeScriptVariable(ctx, scriptId, dataApiResult.Id)
}

func (c *Client) createComputeScriptVariable(ctx context.Context, scriptId int64, dataApi ComputeScriptVariable) (ComputeScriptVariable, error) {
	var dataApiResult ComputeScriptVariable

	body, err := json.Marshal(dataApi)
	if err != nil {
		return dataApiResult, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/compute/script/%d/variables/add", scriptId), body)
	if err != nil {
		return dataApiResult, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err = extractErrorMessage(resp)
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

func (c *Client) UpdateComputeScriptVariable(ctx context.Context, dataApi ComputeScriptVariable) (ComputeScriptVariable, error) {
	id := dataApi.Id
	scriptId := dataApi.ScriptId

	err := c.updateComputeScriptVariable(ctx, scriptId, id, dataApi)
	if err != nil {
		return dataApi, err
	}

	return c.GetComputeScriptVariable(ctx, scriptId, id)
}

func (c *Client) updateComputeScriptVariable(ctx context.Context, scriptId int64, id int64, dataApi ComputeScriptVariable) error {
	dataApi.Id = 0

	body, err := json.Marshal(dataApi)
	if err != nil {
		return err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/compute/script/%d/variables/%d", scriptId, id), body)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err = extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New(resp.Status)
	}

	return nil
}

func (c *Client) DeleteComputeScriptVariable(ctx context.Context, scriptId int64, id int64) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/compute/script/%d/variables/%d", scriptId, id), nil)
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
