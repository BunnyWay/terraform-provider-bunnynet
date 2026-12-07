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
	Id              string   `json:"id"`
	Name            string   `json:"name"`
	Url             string   `json:"url"`
	BlockReads      bool     `json:"block_reads"`
	BlockWrites     bool     `json:"block_writes"`
	SizeMax         string   `json:"size_max"`
	CurrentSize     string   `json:"current_size"`
	StorageRegion   string   `json:"storage_region"`
	PrimaryRegions  []string `json:"primary_regions"`
	ReplicasRegions []string `json:"replicas_regions"`
}

func (c *Client) GetDatabase(ctx context.Context, id string) (Database, error) {
	var data struct {
		Database Database `json:"db"`
	}

	resp, err := c.doJWTRequest(ctx, http.MethodGet, fmt.Sprintf("/edgedb/v2/databases/%s", id), nil)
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
		"name":             data.Name,
		"primary_regions":  data.PrimaryRegions,
		"replicas_regions": data.ReplicasRegions,
		"storage_region":   data.StorageRegion,
	})

	if err != nil {
		return Database{}, err
	}

	resp, err := c.doJWTRequest(ctx, http.MethodPost, "/edgedb/v2/databases", body)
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
		Id string `json:"db_id"`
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
		"primary_regions":  data.PrimaryRegions,
		"replicas_regions": data.ReplicasRegions,
	})

	if err != nil {
		return Database{}, err
	}

	resp, err := c.doJWTRequest(ctx, http.MethodPatch, fmt.Sprintf("/edgedb/v2/databases/%s", data.Id), body)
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
	resp, err := c.doJWTRequest(ctx, http.MethodDelete, fmt.Sprintf("/edgedb/v2/databases/%s", id), nil)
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
