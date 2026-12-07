// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

var ErrNotFound = errors.New("resource not found")
var ErrShieldPlanChangeBlocked = errors.New("The Shield Plan cannot be changed, using features not available in the new plan.")
var ErrShieldWafLimitReached = errors.New("The limit for Custom WAF Rules was reached.")

func extractErrorMessage(resp *http.Response) error {
	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	_ = resp.Body.Close() // @TODO check if still needed
	var responseObj struct {
		Message string `json:"Message"`
	}

	err = json.Unmarshal(bodyResp, &responseObj)
	if err != nil {
		return nil
	}

	return errors.New(responseObj.Message)
}

func extractDatabaseErrorMessage(resp *http.Response) error {
	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	_ = resp.Body.Close() // @TODO check if still needed
	var responseObj struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}

	err = json.Unmarshal(bodyResp, &responseObj)
	if err != nil {
		return nil
	}

	if responseObj.Message != "" {
		return errors.New(responseObj.Message)
	}

	return errors.New(responseObj.Error)
}

func extractMCErrorMessage(resp *http.Response) error {
	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	_ = resp.Body.Close() // @TODO check if still needed

	{
		var responseObj []struct {
			Message string `json:"message"`
		}

		err = json.Unmarshal(bodyResp, &responseObj)
		if err == nil {
			if len(responseObj) == 0 {
				return nil
			}

			return errors.New(responseObj[0].Message)
		}
	}

	{
		var responseObj struct {
			Detail  string `json:"detail"`
			Message string `json:"message"`
		}

		err = json.Unmarshal(bodyResp, &responseObj)
		if err == nil {
			if responseObj.Message != "" {
				return errors.New(responseObj.Message)
			}

			if responseObj.Detail != "" {
				return errors.New(responseObj.Detail)
			}
		}
	}

	var responseMessage string
	err = json.Unmarshal(bodyResp, &responseMessage)
	if err != nil {
		return nil
	}

	return errors.New(responseMessage)
}

func extractShieldErrorMessage(resp *http.Response) error {
	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	_ = resp.Body.Close() // @TODO check if still needed
	var responseObj struct {
		Error struct {
			Message  string `json:"message"`
			ErrorKey string `json:"errorKey"`
		} `json:"error"`
		ErrorResponse struct {
			Message  string `json:"message"`
			ErrorKey string `json:"errorKey"`
		} `json:"errorResponse"`
		ErrorKey string `json:"errorKey"`
		Message  string `json:"message"`
	}

	err = json.Unmarshal(bodyResp, &responseObj)
	if err != nil {
		return nil
	}

	errorKey := responseObj.ErrorKey

	if responseObj.Error.ErrorKey != "" {
		errorKey = responseObj.Error.ErrorKey
	}

	if responseObj.ErrorResponse.ErrorKey != "" {
		errorKey = responseObj.ErrorResponse.ErrorKey
	}

	switch errorKey {
	case "plan_change_blocked.shieldzone":
		return ErrShieldPlanChangeBlocked
	case "limit_reached.waf":
		return ErrShieldWafLimitReached
	case "not_found_or_unauthorised_access.shieldzone":
		return ErrNotFound
	case "not_found_or_unauthorised_access.waf_rule":
		return ErrNotFound
	case "not_found.access_list":
		return ErrNotFound
	case "scopedApiKey.forbidden":
		return errors.New(responseObj.Message)
	}

	return errors.New(errorKey)
}
