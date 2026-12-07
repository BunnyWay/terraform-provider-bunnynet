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

type PullzoneEdgerule struct {
	Id               string                        `json:"Guid,omitempty"`
	Enabled          bool                          `json:"Enabled"`
	Description      string                        `json:"Description"`
	Action           uint8                         `json:"ActionType"`
	ActionParameter1 string                        `json:"ActionParameter1"`
	ActionParameter2 string                        `json:"ActionParameter2"`
	ActionParameter3 string                        `json:"ActionParameter3"`
	ExtraActions     []PullzoneEdgeruleExtraAction `json:"ExtraActions"`
	MatchType        uint8                         `json:"TriggerMatchingType"`
	Triggers         []PullzoneEdgeruleTrigger     `json:"Triggers"`
	OrderIndex       int64                         `json:"OrderIndex,omitempty"`
	PullzoneId       int64                         `json:"-"`
}

type PullzoneEdgeruleExtraAction struct {
	ActionType       uint8  `json:"ActionType"`
	ActionParameter1 string `json:"ActionParameter1"`
	ActionParameter2 string `json:"ActionParameter2"`
	ActionParameter3 string `json:"ActionParameter3"`
}

type PullzoneEdgeruleTrigger struct {
	Type       uint8    `json:"Type"`
	MatchType  uint8    `json:"PatternMatchingType"`
	Patterns   []string `json:"PatternMatches"`
	Parameter1 string   `json:"Parameter1,omitempty"`
	Parameter2 string   `json:"Parameter2,omitempty"`
}

func (c *Client) CreatePullzoneEdgerule(ctx context.Context, data PullzoneEdgerule) (PullzoneEdgerule, error) {
	if data.PullzoneId == 0 {
		return PullzoneEdgerule{}, errors.New("pullzone is required")
	}

	body, err := json.Marshal(data)
	if err != nil {
		return PullzoneEdgerule{}, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/edgerules/addOrUpdate", data.PullzoneId), body)
	if err != nil {
		return PullzoneEdgerule{}, err
	}

	defer utils.Drain(resp.Body)
	pullzoneCache.Delete(data.PullzoneId)

	if resp.StatusCode != http.StatusCreated {
		err := extractErrorMessage(resp)
		if err != nil {
			return PullzoneEdgerule{}, err
		}

		return PullzoneEdgerule{}, errors.New("create pullzone edgerule failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return PullzoneEdgerule{}, err
	}

	dataApiResult := PullzoneEdgerule{}
	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return dataApiResult, err
	}

	dataApiResult.PullzoneId = data.PullzoneId

	return dataApiResult, nil
}

func (c *Client) GetPullzoneEdgerule(ctx context.Context, pullzoneId int64, guid string) (PullzoneEdgerule, error) {
	pullzone, err := c.GetPullzone(ctx, pullzoneId)
	if err != nil {
		return PullzoneEdgerule{}, err
	}

	for _, edgerule := range pullzone.Edgerules {
		if edgerule.Id == guid {
			edgerule.PullzoneId = pullzoneId
			return edgerule, nil
		}
	}

	return PullzoneEdgerule{}, ErrNotFound
}

func (c *Client) DeletePullzoneEdgerule(ctx context.Context, pullzoneId int64, guid string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/pullzone/%d/edgerules/%s", pullzoneId, guid), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)
	pullzoneCache.Delete(pullzoneId)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New("delete pullzone edgerule failed with " + resp.Status)
	}

	return nil
}
