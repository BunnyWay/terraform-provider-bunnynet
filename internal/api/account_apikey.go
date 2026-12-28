// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type AccountApikey struct {
	Id          string                  `json:"Id,omitempty"`
	Name        string                  `json:"Name"`
	Expiry      string                  `json:"Expiry,omitempty"`
	ValidIps    []string                `json:"ValidIps,omitempty"`
	Permissions []string                `json:"Permissions,omitempty"`
	Resources   *AccountApikeyResources `json:"Resources,omitempty"`
	GlobalAllow bool                    `json:"GlobalAllow,omitempty"`

	Apikey string `json:"-"`
}

type AccountApikeyResources struct {
	AuditLog       []AccountApikeyResourceItem `json:"auditlog"`
	Billing        []AccountApikeyResourceItem `json:"billing"`
	Database       []AccountApikeyResourceItem `json:"database"`
	DnsZone        []AccountApikeyResourceItem `json:"dnszone"`
	EdgeScript     []AccountApikeyResourceItem `json:"edgescript"`
	Loadbalancer   []AccountApikeyResourceItem `json:"loadbalancer"`
	MagicContainer []AccountApikeyResourceItem `json:"magiccontainers"`
	Pullzone       []AccountApikeyResourceItem `json:"pullzone"`
	Shield         []AccountApikeyResourceItem `json:"shield"`
	StorageZone    []AccountApikeyResourceItem `json:"storagezone"`
	VideoLibrary   []AccountApikeyResourceItem `json:"videolibrary"`
}

type AccountApikeyResourceItem struct {
	Id string `json:"Id"`
}

func (c *Client) GetAccountApikeyByName(ctx context.Context, name string) (AccountApikey, error) {
	type resultType struct {
		Items []AccountApikey `json:"Items"`

		CurrentPage  int  `json:"CurrentPage"`
		TotalItems   int  `json:"TotalItems"`
		HasMoreItems bool `json:"HasMoreItems"`
	}

	var empty AccountApikey
	var page uint32
	var result resultType

	for {
		page++

		resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/apikey/scoped?perPage=100&page=%d", page), nil)
		if err != nil {
			return empty, err
		}

		if resp.StatusCode != http.StatusOK {
			err := extractErrorMessage(resp)
			if err != nil {
				return empty, err
			}

			return empty, errors.New("list account apikey failed with " + resp.Status)
		}

		bodyResp, err := io.ReadAll(resp.Body)
		if err != nil {
			return empty, err
		}

		err = json.Unmarshal(bodyResp, &result)
		if err != nil {
			return empty, err
		}

		for _, item := range result.Items {
			if item.Name == name {
				return item, nil
			}
		}

		if !result.HasMoreItems {
			break
		}
	}

	return empty, ErrNotFound
}

func (c *Client) GetAccountApikey(ctx context.Context, id string) (AccountApikey, error) {
	var dataApiResult AccountApikey

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/apikey/scoped/%s", id), nil)
	if err != nil {
		return dataApiResult, err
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

func (c *Client) CreateAccountApikey(ctx context.Context, data AccountApikey) (AccountApikey, error) {
	bodyMap := map[string]interface{}{
		"Name":        data.Name,
		"GlobalAllow": data.GlobalAllow,
	}

	if data.Expiry != "" {
		bodyMap["Expiry"] = data.Expiry
	}

	if len(data.ValidIps) > 0 {
		bodyMap["ValidIps"] = data.ValidIps
	}

	if !data.GlobalAllow {
		bodyMap["Permissions"] = data.Permissions

		// Resources
		if data.Resources != nil {
			resources := map[string][]string{}

			if v := accountApiKeyResourcesCreate(data.Resources.Database); v != nil {
				resources["database"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.DnsZone); v != nil {
				resources["dnszone"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.EdgeScript); v != nil {
				resources["edgescript"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.Loadbalancer); v != nil {
				resources["loadbalancer"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.MagicContainer); v != nil {
				resources["magiccontainers"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.Pullzone); v != nil {
				resources["pullzone"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.Shield); v != nil {
				resources["shield"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.StorageZone); v != nil {
				resources["storagezone"] = v
			}

			if v := accountApiKeyResourcesCreate(data.Resources.VideoLibrary); v != nil {
				resources["videolibrary"] = v
			}

			bodyMap["Resources"] = resources
		}
	}

	body, err := json.Marshal(bodyMap)
	if err != nil {
		return data, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/apikey/scoped", body)
	if err != nil {
		return data, err
	}

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return data, err
		}

		return data, errors.New("create account apikey failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	var result struct {
		Id  string `json:"Id"`
		Key string `json:"Key"`
	}

	err = json.Unmarshal(bodyResp, &result)
	if err != nil {
		return data, err
	}

	data.Id = result.Id
	data.Apikey = result.Key

	return data, nil
}

func (c *Client) DeleteAccountApikey(ctx context.Context, id string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/apikey/scoped/%s", id), nil)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New("delete account apikey failed with " + resp.Status)
	}

	return nil
}

func accountApiKeyResourcesCreate(items []AccountApikeyResourceItem) []string {
	if len(items) == 0 {
		return nil
	}

	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.Id)
	}

	return result
}
