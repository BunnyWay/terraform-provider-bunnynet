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
	"slices"
)

type AccountSubuser struct {
	Id        string   `json:"Id,omitempty"`
	Firstname string   `json:"FirstName"`
	Lastname  string   `json:"LastName"`
	Email     string   `json:"Email"`
	Password  string   `json:"Password,omitempty"`
	Roles     []string `json:"Roles"`
}

func (c *Client) GetAccountSubuser(ctx context.Context, id string) (AccountSubuser, error) {
	var data AccountSubuser

	resp, err := c.doJWTRequest(ctx, http.MethodGet, fmt.Sprintf("/team/member/%s", id), nil)
	if err != nil {
		return data, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return data, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		err := extractErrorMessage(resp)
		if err != nil {
			return data, err
		}

		return data, errors.New("get account sub-user failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(bodyResp, &data)
	if err != nil {
		return data, err
	}

	accountSubuserCleanupPermissions(&data)

	return data, nil
}

func (c *Client) GetAccountSubuserByEmail(ctx context.Context, email string) (AccountSubuser, error) {
	var result struct {
		Items        []AccountSubuser
		CurrentPage  uint64
		TotalItems   uint64
		HasMoreItems bool
	}

	resp, err := c.doJWTRequest(ctx, http.MethodGet, "/team/member", nil)
	if err != nil {
		return AccountSubuser{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return AccountSubuser{}, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return AccountSubuser{}, err
		}

		return AccountSubuser{}, errors.New("list account sub-user failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return AccountSubuser{}, err
	}

	err = json.Unmarshal(bodyResp, &result)
	if err != nil {
		return AccountSubuser{}, err
	}

	for _, item := range result.Items {
		if item.Email == email {
			accountSubuserCleanupPermissions(&item)
			return item, nil
		}
	}

	return AccountSubuser{}, nil
}

func (c *Client) CreateAccountSubuser(ctx context.Context, data AccountSubuser) (AccountSubuser, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return AccountSubuser{}, err
	}

	resp, err := c.doJWTRequest(ctx, http.MethodPost, "/team/member", body)
	if err != nil {
		return AccountSubuser{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		err := extractErrorMessage(resp)
		if err != nil {
			return AccountSubuser{}, err
		}

		return AccountSubuser{}, errors.New("create account sub-user failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return AccountSubuser{}, err
	}

	var dataApiResult AccountSubuser
	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return AccountSubuser{}, err
	}

	utils.Drain(resp.Body) // force drain before the next request

	return c.GetAccountSubuser(ctx, dataApiResult.Id)
}

func (c *Client) UpdateAccountSubuser(ctx context.Context, data AccountSubuser) (AccountSubuser, error) {
	accountSubuserCleanupPermissions(&data)
	id := data.Id
	data.Id = ""

	body, err := json.Marshal(data)
	if err != nil {
		return AccountSubuser{}, err
	}

	resp, err := c.doJWTRequest(ctx, http.MethodPost, fmt.Sprintf("/team/member/%s", id), body)
	if err != nil {
		return AccountSubuser{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return AccountSubuser{}, err
		}

		return AccountSubuser{}, errors.New("update account sub-user failed with " + resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	return c.GetAccountSubuser(ctx, id)
}

func (c *Client) DeleteAccountSubuser(ctx context.Context, id string) error {
	resp, err := c.doJWTRequest(ctx, http.MethodDelete, fmt.Sprintf("/team/member/%s", id), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New("delete account sub-user failed with " + resp.Status)
	}

	return nil
}

func accountSubuserCleanupPermissions(data *AccountSubuser) {
	for i, p := range data.Roles {
		if p == "Subuser" {
			data.Roles = slices.Delete(data.Roles, i, i+1)
		}
	}
}
