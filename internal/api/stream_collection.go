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

type StreamCollection struct {
	Id        string `json:"guid,omitempty"`
	Name      string `json:"Name"`
	LibraryId int64  `json:"videoLibraryId"`
}

func (c *Client) GetStreamCollection(ctx context.Context, libraryId int64, id string) (StreamCollection, error) {
	var data StreamCollection

	library, err := c.GetStreamLibrary(ctx, libraryId)
	if err != nil {
		return data, err
	}

	resp, err := c.doStreamRequest(ctx, library, http.MethodGet, fmt.Sprintf("collections/%s", id), nil)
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

		return data, errors.New("get stream collection failed with " + resp.Status)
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

func (c *Client) CreateStreamCollection(ctx context.Context, dataApi StreamCollection) (StreamCollection, error) {
	body, err := json.Marshal(dataApi)
	if err != nil {
		return StreamCollection{}, err
	}

	library, err := c.GetStreamLibrary(ctx, dataApi.LibraryId)
	if err != nil {
		return StreamCollection{}, err
	}

	resp, err := c.doStreamRequest(ctx, library, http.MethodPost, "collections", body)
	if err != nil {
		return StreamCollection{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return StreamCollection{}, err
		}

		return StreamCollection{}, errors.New("create stream collection failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return StreamCollection{}, err
	}

	dataApiResult := StreamCollection{}
	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return dataApiResult, err
	}

	return dataApiResult, nil
}

func (c *Client) UpdateStreamCollection(ctx context.Context, dataApi StreamCollection) (StreamCollection, error) {
	id := dataApi.Id

	body, err := json.Marshal(dataApi)
	if err != nil {
		return StreamCollection{}, err
	}

	library, err := c.GetStreamLibrary(ctx, dataApi.LibraryId)
	if err != nil {
		return StreamCollection{}, err
	}

	resp, err := c.doStreamRequest(ctx, library, http.MethodPost, fmt.Sprintf("collections/%s", id), body)
	if err != nil {
		return StreamCollection{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return StreamCollection{}, err
		}

		return StreamCollection{}, errors.New("update stream collection failed with " + resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	dataApiResult, err := c.GetStreamCollection(ctx, dataApi.LibraryId, id)
	if err != nil {
		return dataApiResult, err
	}

	return dataApiResult, nil
}

func (c *Client) DeleteStreamCollection(ctx context.Context, libraryId int64, id string) error {
	library, err := c.GetStreamLibrary(ctx, libraryId)
	if err != nil {
		return err
	}

	resp, err := c.doStreamRequest(ctx, library, http.MethodDelete, fmt.Sprintf("collections/%s", id), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New("delete stream collection failed with " + resp.Status)
	}

	return nil
}
