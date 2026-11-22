package api_client

import (
	"net/http"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

type BlogClient struct {
	quollix *QuollixClient
}

func (c *BlogClient) MarkChecked() (int, string, error) {
	request, err := http.NewRequest(http.MethodPost, c.quollix.Parent.RootUrl+api.Paths.BackendBlogMarkChecked, nil)
	if err != nil {
		return 0, "", err
	}
	u.SetCookieHeaders(request, c.quollix.Parent)

	response, err := noRedirectHttpClient.Do(request)
	if err != nil {
		return 0, "", err
	}
	defer u.Close(response.Body)

	redirectURL := ""
	if location := response.Header.Get("Location"); location != "" {
		redirect, err := response.Location()
		if err != nil {
			return response.StatusCode, "", err
		}
		redirectURL = redirect.String()
	}

	return response.StatusCode, redirectURL, nil
}
