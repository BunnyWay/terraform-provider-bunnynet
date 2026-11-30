// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"net/http"
)

type PullzoneHostname struct {
	Id                int64  `json:"Id,omitempty"`
	PullzoneId        int64  `json:"-"`
	Name              string `json:"Value"`
	IsSystemHostname  bool   `json:"IsSystemHostname"`
	IsManagedHostname bool   `json:"IsManagedHostname"`
	HasCertificate    bool   `json:"HasCertificate"`
	ForceSSL          bool   `json:"ForceSSL"`
	Certificate       string `json:"Certificate"`
	CertificateKey    string `json:"CertificateKey"`
}

func (c *Client) CreatePullzoneHostname(ctx context.Context, data PullzoneHostname) (PullzoneHostname, error) {
	pullzoneId := data.PullzoneId
	if pullzoneId == 0 {
		return PullzoneHostname{}, errors.New("pullzone is required")
	}

	pullzone, err := c.GetPullzone(ctx, data.PullzoneId)
	if err != nil {
		return PullzoneHostname{}, err
	}

	for hostnameIdx, h := range pullzone.Hostnames {
		if h.Name != data.Name {
			continue
		}

		if h.IsSystemHostname || h.IsManagedHostname {
			data.Id = pullzone.Hostnames[hostnameIdx].Id
			data.PullzoneId = pullzone.Id

			return c.UpdatePullzoneHostname(ctx, data, pullzone.Hostnames[hostnameIdx])
		}

		return PullzoneHostname{}, errors.New("The hostname is already registed for this pullzone")
	}

	body, err := json.Marshal(map[string]string{
		"Hostname": data.Name,
	})

	if err != nil {
		return PullzoneHostname{}, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/addHostname", pullzoneId), body)
	if err != nil {
		return PullzoneHostname{}, err
	}

	defer utils.Drain(resp.Body)
	pullzoneCache.Delete(pullzoneId)

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return PullzoneHostname{}, errors.New("addHostname failed: " + err.Error())
		}

		return PullzoneHostname{}, errors.New("addHostname failed with " + resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	pullzone, err = c.GetPullzone(ctx, pullzoneId)
	if err != nil {
		return PullzoneHostname{}, err
	}

	for _, hostname := range pullzone.Hostnames {
		if hostname.Name == data.Name {
			previousData := PullzoneHostname{
				HasCertificate: hostname.HasCertificate,
				ForceSSL:       hostname.ForceSSL,
			}
			hostname.PullzoneId = pullzoneId
			hostname.HasCertificate = data.HasCertificate
			hostname.ForceSSL = data.ForceSSL
			hostname.Certificate = data.Certificate
			hostname.CertificateKey = data.CertificateKey

			return c.UpdatePullzoneHostname(ctx, hostname, previousData)
		}
	}

	return PullzoneHostname{}, errors.New("Hostname not found")
}

func (c *Client) UpdatePullzoneHostname(ctx context.Context, data PullzoneHostname, previousData PullzoneHostname) (PullzoneHostname, error) {
	pullzoneId := data.PullzoneId
	if pullzoneId == 0 {
		return PullzoneHostname{}, errors.New("pullzone is required")
	}

	if data.IsSystemHostname && previousData.HasCertificate && !data.HasCertificate {
		return PullzoneHostname{}, errors.New("removing a certificate from an internal hostname is not supported")
	}

	shouldRemoveCustomCertificate := len(previousData.Certificate) > 0 && len(data.Certificate) == 0
	didNotHaveAManagedCertificate := (!previousData.HasCertificate && data.HasCertificate) || (shouldRemoveCustomCertificate)
	hasCustomCertificate := len(data.Certificate) > 0 && len(data.CertificateKey) > 0

	shouldRemoveCertificate := !data.IsSystemHostname && (shouldRemoveCustomCertificate || previousData.HasCertificate && !data.HasCertificate)
	shouldAddCustomCertificate := !data.IsSystemHostname && data.HasCertificate && hasCustomCertificate && data.Certificate != previousData.Certificate
	shouldAddManagedCertificate := !data.IsSystemHostname && data.HasCertificate && !hasCustomCertificate && didNotHaveAManagedCertificate
	shouldSetForceSsl := previousData.ForceSSL != data.ForceSSL

	if shouldRemoveCertificate {
		body, err := json.Marshal(map[string]interface{}{
			"Hostname": data.Name,
		})

		if err != nil {
			return PullzoneHostname{}, err
		}

		resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/pullzone/%d/removeCertificate", pullzoneId), body)
		if err != nil {
			return PullzoneHostname{}, err
		}

		defer utils.Drain(resp.Body)
		pullzoneCache.Delete(pullzoneId)

		if resp.StatusCode != http.StatusNoContent {
			err := extractErrorMessage(resp)
			if err != nil {
				return PullzoneHostname{}, errors.New("removeCertificate failed: " + err.Error())
			}

			return PullzoneHostname{}, errors.New("removeCertificate failed with " + resp.Status)
		}

		utils.Drain(resp.Body) // force drain before the next request
	}

	if shouldAddCustomCertificate {
		certificateB64 := base64.StdEncoding.EncodeToString([]byte(data.Certificate))
		certificateKeyB64 := base64.StdEncoding.EncodeToString([]byte(data.CertificateKey))

		body, err := json.Marshal(map[string]interface{}{
			"Hostname":       data.Name,
			"Certificate":    certificateB64,
			"CertificateKey": certificateKeyB64,
		})

		if err != nil {
			return PullzoneHostname{}, err
		}

		resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/addCertificate", pullzoneId), body)
		if err != nil {
			return PullzoneHostname{}, err
		}

		defer utils.Drain(resp.Body)
		pullzoneCache.Delete(pullzoneId)

		if resp.StatusCode != http.StatusNoContent {
			err := extractErrorMessage(resp)
			if err != nil {
				return PullzoneHostname{}, errors.New("addCertificate failed: " + err.Error())
			}

			return PullzoneHostname{}, errors.New("addCertificate failed with " + resp.Status)
		}

		utils.Drain(resp.Body) // force drain before the next request
	}

	if shouldAddManagedCertificate {
		resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/pullzone/loadFreeCertificate?hostname=%s", data.Name), nil)
		if err != nil {
			return PullzoneHostname{}, err
		}

		defer utils.Drain(resp.Body)
		pullzoneCache.Delete(pullzoneId)

		if resp.StatusCode != http.StatusOK {
			err := extractErrorMessage(resp)
			if err != nil {
				return PullzoneHostname{}, errors.New("loadFreeCertificate failed: " + err.Error())
			}

			return PullzoneHostname{}, errors.New("loadFreeCertificate failed with " + resp.Status)
		}

		utils.Drain(resp.Body) // force drain before the next request
	}

	if shouldSetForceSsl {
		body, err := json.Marshal(map[string]interface{}{
			"ForceSSL": data.ForceSSL,
			"Hostname": data.Name,
		})

		if err != nil {
			return PullzoneHostname{}, err
		}

		resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/setForceSSL", pullzoneId), body)
		if err != nil {
			return PullzoneHostname{}, err
		}

		defer utils.Drain(resp.Body)
		pullzoneCache.Delete(pullzoneId)

		if resp.StatusCode != http.StatusNoContent {
			err := extractErrorMessage(resp)
			if err != nil {
				return PullzoneHostname{}, errors.New("forceSSL failed: " + err.Error())
			}

			return PullzoneHostname{}, errors.New("forceSSL failed with " + resp.Status)
		}

		utils.Drain(resp.Body) // force drain before the next request
	}

	return c.GetPullzoneHostname(ctx, pullzoneId, data.Id)
}

func (c *Client) GetPullzoneHostname(ctx context.Context, pullzoneId int64, id int64) (PullzoneHostname, error) {
	pullzone, err := c.GetPullzone(ctx, pullzoneId)
	if err != nil {
		return PullzoneHostname{}, err
	}

	for _, hostname := range pullzone.Hostnames {
		if hostname.Id == id {
			hostname.PullzoneId = pullzoneId
			return hostname, nil
		}
	}

	return PullzoneHostname{}, ErrNotFound
}

func (c *Client) GetPullzoneHostnameByName(ctx context.Context, pullzoneId int64, hostname string) (PullzoneHostname, error) {
	pullzone, err := c.GetPullzone(ctx, pullzoneId)
	if err != nil {
		return PullzoneHostname{}, err
	}

	for _, v := range pullzone.Hostnames {
		if v.Name == hostname {
			v.PullzoneId = pullzoneId
			return v, nil
		}
	}

	return PullzoneHostname{}, errors.New("Hostname not found")
}

func (c *Client) DeletePullzoneHostname(ctx context.Context, pullzoneId int64, hostname string) error {
	body, err := json.Marshal(map[string]interface{}{
		"Hostname": hostname,
	})

	if err != nil {
		return err
	}

	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/pullzone/%d/removeHostname", pullzoneId), body)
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
			return errors.New("delete failed: " + err.Error())
		}

		return errors.New("delete failed with " + resp.Status)
	}

	return nil
}
