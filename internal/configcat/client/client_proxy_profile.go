package client

import sw "github.com/configcat/configcat-publicapi-go-client/v3"

func (client *Client) GetProxyProfiles(organizationId string) (*sw.ProxyProfileListModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.GetProxyProfiles(client.GetAuthContext(), organizationId).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) GetProxyProfile(proxyProfileId string) (*sw.ProxyProfileModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.GetProxyProfile(client.GetAuthContext(), proxyProfileId).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) CreateProxyProfile(organizationId string, body sw.CreateOrUpdateProxyProfileRequest) (*sw.ProxyProfileModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.CreateProxyProfile(
		client.GetAuthContext(),
		organizationId).CreateOrUpdateProxyProfileRequest(body).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) UpdateProxyProfile(proxyProfileId string, body sw.CreateOrUpdateProxyProfileRequest) (*sw.ProxyProfileModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.ReplaceProxyProfile(
		client.GetAuthContext(),
		proxyProfileId).CreateOrUpdateProxyProfileRequest(body).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) DeleteProxyProfile(proxyProfileId string) error {
	response, err := client.apiClient.ProxyProfilesAPI.DeleteProxyProfile(
		client.GetAuthContext(),
		proxyProfileId).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return error
}

func (client *Client) GenerateProxyProfileSecret(proxyProfileId string) (*sw.ProxyProfileSecretModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.GenerateProxyProfileSecret(client.GetAuthContext(), proxyProfileId).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) GetProxyProfileSdkKeys(proxyProfileId string) (*sw.ProxyProfileSdkKeysListModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.GetProxyProfileSdkKeys(client.GetAuthContext(), proxyProfileId).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) SelectProxyProfileSdkKeys(proxyProfileId string, body sw.ProxyProfileSdkKeysRequest) (*sw.ProxyProfileSdkKeysListModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.SelectProxyProfileSdkKeys(
		client.GetAuthContext(),
		proxyProfileId).ProxyProfileSdkKeysRequest(body).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}

func (client *Client) DeselectProxyProfileSdkKeys(proxyProfileId string, body sw.ProxyProfileSdkKeysRequest) (*sw.ProxyProfileSdkKeysListModel, error) {
	model, response, err := client.apiClient.ProxyProfilesAPI.DeselectProxyProfileSdkKeys(
		client.GetAuthContext(),
		proxyProfileId).ProxyProfileSdkKeysRequest(body).Execute()
	error := handleAPIError(err)
	if response != nil && response.Body != nil {
		defer closeResponseBody(response)
	}
	return model, error
}
