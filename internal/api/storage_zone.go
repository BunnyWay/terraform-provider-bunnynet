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

type StorageZone struct {
	Id                 int64    `json:"Id,omitempty"`
	Name               string   `json:"Name,omitempty"`
	Password           string   `json:"Password,omitempty"`
	ReadOnlyPassword   string   `json:"ReadOnlyPassword,omitempty"`
	Region             string   `json:"Region,omitempty"`
	ReplicationRegions []string `json:"ReplicationRegions,omitempty"`
	StorageHostname    string   `json:"StorageHostname,omitempty"`
	S3Hostname         string   `json:"S3Hostname,omitempty"`
	StorageZoneType    uint8    `json:"StorageZoneType,omitempty"`
	ZoneTier           uint8    `json:"ZoneTier,omitempty"`
	Custom404FilePath  string   `json:"Custom404FilePath,omitempty"`
	Rewrite404To200    bool     `json:"Rewrite404To200"`
	DateModified       string   `json:"DateModified,omitempty"`
	FtpEnabled         bool     `json:"FtpEnabled,omitempty"`
	SftpEnabled        bool     `json:"SftpEnabled,omitempty"`
}

func (c *Client) GetStorageZone(ctx context.Context, id int64) (StorageZone, error) {
	var data StorageZone

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/storagezone/%d", id), nil)
	if err != nil {
		return data, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return data, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return data, err
		}

		return data, errors.New("get storage zone failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(bodyResp, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func (c *Client) CreateStorageZone(ctx context.Context, data StorageZone) (StorageZone, error) {
	var dataApiResult StorageZone

	body, err := json.Marshal(map[string]interface{}{
		"Name":               data.Name,
		"ZoneTier":           data.ZoneTier,
		"Region":             data.Region,
		"ReplicationRegions": data.ReplicationRegions,
		"StorageZoneType":    data.StorageZoneType,
		"FtpEnabled":         data.FtpEnabled,
		"SftpEnabled":        data.SftpEnabled,
	})

	if err != nil {
		return dataApiResult, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/storagezone", body)
	if err != nil {
		return dataApiResult, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		err := extractErrorMessage(resp)
		if err != nil {
			return dataApiResult, err
		}

		return dataApiResult, errors.New("create storage zone failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return dataApiResult, err
	}

	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return dataApiResult, err
	}

	utils.Drain(resp.Body) // force drain before the next request

	data.Id = dataApiResult.Id
	return c.UpdateStorageZone(ctx, data)
}

func (c *Client) UpdateStorageZone(ctx context.Context, dataApi StorageZone) (StorageZone, error) {
	id := dataApi.Id

	dataUpdate := map[string]interface{}{
		"Rewrite404To200":   dataApi.Rewrite404To200,
		"ReplicationZones":  dataApi.ReplicationRegions,
		"Custom404FilePath": dataApi.Custom404FilePath,
		"FtpEnabled":        dataApi.FtpEnabled,
		"SftpEnabled":       dataApi.SftpEnabled,
	}

	body, err := json.Marshal(dataUpdate)
	if err != nil {
		return StorageZone{}, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/storagezone/%d", id), body)
	if err != nil {
		return StorageZone{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return StorageZone{}, err
		}

		return StorageZone{}, errors.New("update storage zone failed with " + resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	dataApiResult, err := c.GetStorageZone(ctx, id)
	if err != nil {
		return dataApiResult, err
	}

	return dataApiResult, nil
}

func (c *Client) DeleteStorageZone(ctx context.Context, id int64) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/storagezone/%d", id), nil)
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

		return errors.New("delete storage zone failed with " + resp.Status)
	}

	return nil
}
