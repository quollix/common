package api_client

import (
	"encoding/json"

	"github.com/quollix/common/quollix/api"
)

type RedirectsClient struct {
	quollix *QuollixClient
}

func (c *RedirectsClient) List() ([]api.RedirectDto, error) {
	body, err := c.quollix.Parent.DoRequest(api.Paths.BackendRedirectsList, nil)
	if err != nil {
		return nil, err
	}
	var redirects []api.RedirectDto
	return redirects, json.Unmarshal(body, &redirects)
}

func (c *RedirectsClient) Add(sourceDomain, targetDomain string) error {
	_, err := c.quollix.Parent.DoRequest(api.Paths.BackendRedirectsAdd, api.RedirectDto{
		SourceDomain: sourceDomain,
		TargetDomain: targetDomain,
	})
	return err
}

func (c *RedirectsClient) Delete(sourceDomain string) error {
	_, err := c.quollix.Parent.DoRequest(api.Paths.BackendRedirectsDelete, api.RedirectDeleteRequest{SourceDomain: sourceDomain})
	return err
}
