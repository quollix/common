package api_client

import (
	"encoding/json"

	"github.com/quollix/common/quollix/api"
)

type AppDomainsClient struct {
	quollix *QuollixClient
}

func (c *AppDomainsClient) List() ([]api.AppDomainDto, error) {
	body, err := c.quollix.Parent.DoRequest(api.Paths.BackendAppDomainsList, nil)
	if err != nil {
		return nil, err
	}
	var appDomains []api.AppDomainDto
	return appDomains, json.Unmarshal(body, &appDomains)
}

func (c *AppDomainsClient) Add(sourceDomain, containerName string) error {
	_, err := c.quollix.Parent.DoRequest(api.Paths.BackendAppDomainsAdd, api.AppDomainDto{
		SourceDomain:  sourceDomain,
		ContainerName: containerName,
	})
	return err
}

func (c *AppDomainsClient) Delete(sourceDomain string) error {
	_, err := c.quollix.Parent.DoRequest(api.Paths.BackendAppDomainsDelete, api.AppDomainDeleteRequest{SourceDomain: sourceDomain})
	return err
}
