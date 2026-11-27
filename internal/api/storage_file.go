// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"io"
	"net/http"
	"strings"
)

type StorageFile struct {
	Id          string
	Zone        int64
	Path        string
	Length      uint64
	ContentType string
	DateCreated string
	LastChanged string
	Checksum    string

	FileContents io.Reader
}

func (c *Client) GetStorageFile(ctx context.Context, zoneId int64, path string) (StorageFile, error) {
	zone, err := c.GetStorageZone(ctx, zoneId)
	if err != nil {
		return StorageFile{}, err
	}

	resp, err := c.doStorageFileRequest(ctx, zone, "DESCRIBE", path)
	if err != nil {
		return StorageFile{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return StorageFile{}, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		return StorageFile{}, err
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return StorageFile{}, err
	}

	tflog.Debug(ctx, fmt.Sprintf("DESCRIBE https://%s/%s/%s", zone.StorageHostname, zone.Name, path), map[string]interface{}{
		"status":   resp.Status,
		"response": string(bodyResp),
	})

	var obj struct {
		Guid            string `json:"Guid"`
		StorageZoneName string `json:"StorageZoneName"`
		Path            string `json:"Path"`
		ObjectName      string `json:"ObjectName"`
		Length          int    `json:"Length"`
		LastChanged     string `json:"LastChanged"`
		ServerId        int    `json:"ServerId"`
		ArrayNumber     int    `json:"ArrayNumber"`
		IsDirectory     bool   `json:"IsDirectory"`
		UserId          string `json:"UserId"`
		ContentType     string `json:"ContentType"`
		DateCreated     string `json:"DateCreated"`
		StorageZoneId   int    `json:"StorageZoneId"`
		Checksum        string `json:"Checksum"`
		ReplicatedZones string `json:"ReplicatedZones"`
	}

	err = json.Unmarshal(bodyResp, &obj)
	if err != nil {
		return StorageFile{}, err
	}

	dataResult := StorageFile{
		Id:          obj.Guid,
		Zone:        int64(obj.StorageZoneId),
		Path:        path,
		Length:      uint64(obj.Length),
		ContentType: obj.ContentType,
		DateCreated: obj.DateCreated,
		LastChanged: obj.LastChanged,
		Checksum:    obj.Checksum,
	}

	return dataResult, nil
}

func (c *Client) CreateStorageFile(ctx context.Context, data StorageFile) (StorageFile, error) {
	zone, err := c.GetStorageZone(ctx, data.Zone)
	if err != nil {
		return StorageFile{}, err
	}

	// @TODO do not read entire file into memory
	body, err := io.ReadAll(data.FileContents)
	if err != nil {
		return StorageFile{}, err
	}

	resp, err := c.doStorageFilePut(ctx, zone, data.Path, data.ContentType, body)
	if err != nil {
		return StorageFile{}, err
	}

	utils.Drain(resp.Body)

	tflog.Debug(ctx, fmt.Sprintf("PUT https://%s/%s/%s", zone.StorageHostname, zone.Name, data.Path), map[string]interface{}{
		"status": resp.Status,
	})

	if resp.StatusCode != http.StatusCreated {
		return StorageFile{}, errors.New(resp.Status)
	}

	return c.GetStorageFile(ctx, data.Zone, data.Path)
}

func (c *Client) UpdateStorageFile(ctx context.Context, data StorageFile) (StorageFile, error) {
	return c.CreateStorageFile(ctx, data)
}

func (c *Client) DeleteStorageFile(ctx context.Context, zoneId int64, path string) error {
	zone, err := c.GetStorageZone(ctx, zoneId)
	if err != nil {
		return err
	}

	resp, err := c.doStorageFileRequest(ctx, zone, http.MethodDelete, path)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	tflog.Debug(ctx, fmt.Sprintf("DELETE https://%s/%s/%s", zone.StorageHostname, zone.Name, path), map[string]interface{}{
		"status": resp.Status,
	})

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}

	return nil
}

func storageFileGenerateChecksum(content []byte) (string, error) {
	hasher := sha256.New()
	_, err := hasher.Write(content)
	if err != nil {
		return "", err
	}

	return strings.ToUpper(fmt.Sprintf("%x", hasher.Sum(nil))), nil
}
