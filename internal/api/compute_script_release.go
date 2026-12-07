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

type ComputeScriptRelease struct {
	Id   int64  `json:"Id,omitempty"`
	Uuid string `json:"Uuid"`
	Note string `json:"Note"`
	Code string `json:"Code"`
}

func (c *Client) GetComputeScriptActiveRelease(ctx context.Context, scriptId int64) (ComputeScriptRelease, error) {
	var response ComputeScriptRelease

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/compute/script/%d/releases/active", scriptId), nil)
	if err != nil {
		return response, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return response, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err = extractErrorMessage(resp)
		if err != nil {
			return response, err
		}

		return response, errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}

	err = json.Unmarshal(bodyResp, &response)
	return response, err
}
