package api_client

import (
	"crypto/tls"
	"fmt"
	"net/http"

	api "github.com/quollix/common/quollix/api"

	u "github.com/quollix/common/utils"
)

var httpClient = &http.Client{
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // #nosec G402: tests intentionally connect to the local test certificate
		},
	},
}

type QuollixClient struct {
	Parent  *u.ComponentClient
	Logs    *LogsClient
	Metrics *MetricsClient

	Auth           *AuthClient
	Users          *UsersClient
	Apps           *QuollixAppsClient
	Backups        *QuollixBackupsClient
	Settings       *QuollixSettingsClient
	Maintenance    *QuollixMaintenanceClient
	Certificates   *QuollixCertificatesClient
	Frontend       *QuollixFrontendClient
	Test           *QuollixTestClient
	AppAccess      *AppAccessClient
	AppMaintainers *AppMaintainersClient
	Email          *EmailClient
	Blog           *BlogClient
	Groups         *GroupsClient
	OidcProviders  *OidcAuthProvidersClient
	OidcClients    *OidcRelyingPartiesClient
	Redirects      *RedirectsClient
	AppDomains     *AppDomainsClient
}

func NewQuollixClient() *QuollixClient {
	return NewQuollixClientForRootUrl(fmt.Sprintf("https://%slocalhost", api.BrandAppDomainPrefix))
}

func NewQuollixClientForRootUrl(rootUrl string) *QuollixClient {
	parent := &u.ComponentClient{
		Cookie:            nil,
		SetCookieHeader:   true,
		RootUrl:           rootUrl,
		VerifyCertificate: false,
	}
	return NewQuollixClientWithParent(parent)
}

func NewQuollixClientWithParent(parent *u.ComponentClient) *QuollixClient {
	client := &QuollixClient{Parent: parent}
	client.Logs = &LogsClient{quollix: client}
	client.Metrics = &MetricsClient{quollix: client}
	client.Auth = &AuthClient{quollix: client}
	client.Users = &UsersClient{quollix: client}
	client.Apps = &QuollixAppsClient{quollix: client}
	client.Backups = &QuollixBackupsClient{quollix: client}
	client.Settings = &QuollixSettingsClient{quollix: client}
	client.Maintenance = &QuollixMaintenanceClient{quollix: client}
	client.Certificates = &QuollixCertificatesClient{quollix: client}
	client.Frontend = &QuollixFrontendClient{quollix: client}
	client.Test = &QuollixTestClient{quollix: client}
	client.AppAccess = &AppAccessClient{quollix: client}
	client.AppMaintainers = &AppMaintainersClient{quollix: client}
	client.Email = &EmailClient{quollix: client}
	client.Blog = &BlogClient{quollix: client}
	client.Groups = &GroupsClient{quollix: client}
	client.OidcProviders = &OidcAuthProvidersClient{quollix: client}
	client.OidcClients = &OidcRelyingPartiesClient{quollix: client}
	client.Redirects = &RedirectsClient{quollix: client}
	client.AppDomains = &AppDomainsClient{quollix: client}
	return client
}
