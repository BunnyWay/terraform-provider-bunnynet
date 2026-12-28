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

type Database struct {
	Id              string   `json:"Id"`
	Name            string   `json:"Name"`
	Url             string   `json:"Url"`
	StorageRegion   string   `json:"StorageRegion"`
	PrimaryRegions  []string `json:"PrimaryRegions"`
	ReplicasRegions []string `json:"ReplicasRegions"`
}

func (c *Client) GetDatabase(ctx context.Context, id string) (Database, error) {
	var data struct {
		Database Database `json:"Db"`
	}

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/database/v3/databases/%s", id), nil)
	if err != nil {
		return data.Database, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return data.Database, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := extractDatabaseErrorMessage(resp)
		if err != nil {
			return data.Database, err
		}

		return data.Database, errors.New("get database failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data.Database, err
	}

	err = json.Unmarshal(bodyResp, &data)
	if err != nil {
		return data.Database, err
	}

	return data.Database, nil
}

func (c *Client) CreateDatabase(ctx context.Context, data Database) (Database, error) {
	body, err := json.Marshal(map[string]interface{}{
		"Name":            data.Name,
		"StorageRegion":   data.StorageRegion,
		"PrimaryRegions":  data.PrimaryRegions,
		"ReplicasRegions": data.ReplicasRegions,
	})

	if err != nil {
		return Database{}, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/database/v3/databases", body)
	if err != nil {
		return Database{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractDatabaseErrorMessage(resp)
		if err != nil {
			return Database{}, err
		}

		return Database{}, errors.New("create database failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return Database{}, err
	}

	var dataApiResult struct {
		Id string `json:"DbId"`
	}

	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return Database{}, err
	}

	utils.Drain(resp.Body) // force drain before the next request

	return c.GetDatabase(ctx, dataApiResult.Id)
}

func (c *Client) UpdateDatabase(ctx context.Context, data Database) (Database, error) {
	body, err := json.Marshal(map[string]interface{}{
		"PrimaryRegions":  data.PrimaryRegions,
		"ReplicasRegions": data.ReplicasRegions,
	})

	if err != nil {
		return Database{}, err
	}

	resp, err := c.doRequest(ctx, http.MethodPatch, fmt.Sprintf("/database/v3/databases/%s", data.Id), body)
	if err != nil {
		return Database{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractDatabaseErrorMessage(resp)
		if err != nil {
			return Database{}, err
		}

		return Database{}, errors.New("update database failed with " + resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	return c.GetDatabase(ctx, data.Id)
}

func (c *Client) DeleteDatabase(ctx context.Context, id string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/database/v3/databases/%s", id), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := extractDatabaseErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New("delete database failed with " + resp.Status)
	}

	return nil
}
