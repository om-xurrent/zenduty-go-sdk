package client

import (
	"encoding/json"
	"fmt"
)

type WebhookConfigurationService service

// WebhookConfigurationEvents are the events an account webhook can subscribe to.
var WebhookConfigurationEvents = []string{"oncall_change", "incident_create", "incident_acknowledge", "incident_resolve"}

// WebhookConfiguration is an account-level outgoing webhook. Reads return
// masked secrets, so a caller cannot send back what is stored: an empty
// AuthSecretKey or APIKey is left out of the request and keeps the stored
// value. To clear a stored secret, set ClearAuthSecretKey or ClearAPIKey (see
// MarshalJSON). An empty Filter clears the filter.
type WebhookConfiguration struct {
	UniqueID      string   `json:"unique_id,omitempty"`
	URL           string   `json:"url"`
	Event         []string `json:"event"`
	AuthSecretKey string   `json:"auth_secret_key,omitempty"`
	APIKey        string   `json:"api_key,omitempty"`
	Filter        string   `json:"filter"`

	ClearAuthSecretKey bool `json:"-"`
	ClearAPIKey        bool `json:"-"`
}

// MarshalJSON sends an empty secret, which clears the stored one, when its
// Clear flag is set. The fields stay plain strings so that callers written
// against the first release of this type keep compiling.
func (w WebhookConfiguration) MarshalJSON() ([]byte, error) {
	type alias WebhookConfiguration
	out := struct {
		alias
		AuthSecretKey *string `json:"auth_secret_key,omitempty"`
		APIKey        *string `json:"api_key,omitempty"`
	}{alias: alias(w)}
	if w.AuthSecretKey != "" || w.ClearAuthSecretKey {
		out.AuthSecretKey = &w.AuthSecretKey
	}
	if w.APIKey != "" || w.ClearAPIKey {
		out.APIKey = &w.APIKey
	}
	return json.Marshal(out)
}

const webhookConfigurationsPath = "/api/v2/account/webhookconfiguration/"

func (c *WebhookConfigurationService) CreateWebhookConfiguration(config *WebhookConfiguration) (*WebhookConfiguration, error) {
	body, err := c.client.newRequestDo("POST", webhookConfigurationsPath, config)
	if err != nil {
		return nil, err
	}
	var w WebhookConfiguration
	if err := json.Unmarshal(body.BodyBytes, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

func (c *WebhookConfigurationService) GetWebhookConfigurations() ([]WebhookConfiguration, error) {
	var all []WebhookConfiguration
	err := c.client.getAll(webhookConfigurationsPath, func(results []byte) error {
		var page []WebhookConfiguration
		if err := json.Unmarshal(results, &page); err != nil {
			return err
		}
		all = append(all, page...)
		return nil
	})
	return all, err
}

func (c *WebhookConfigurationService) GetWebhookConfiguration(id string) (*WebhookConfiguration, error) {
	path := fmt.Sprintf("%s%s/", webhookConfigurationsPath, id)
	body, err := c.client.newRequestDo("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var w WebhookConfiguration
	if err := json.Unmarshal(body.BodyBytes, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

func (c *WebhookConfigurationService) UpdateWebhookConfiguration(id string, config *WebhookConfiguration) (*WebhookConfiguration, error) {
	path := fmt.Sprintf("%s%s/", webhookConfigurationsPath, id)
	body, err := c.client.newRequestDo("PATCH", path, config)
	if err != nil {
		return nil, err
	}
	var w WebhookConfiguration
	if err := json.Unmarshal(body.BodyBytes, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

func (c *WebhookConfigurationService) DeleteWebhookConfiguration(id string) error {
	path := fmt.Sprintf("%s%s/", webhookConfigurationsPath, id)
	_, err := c.client.newRequestDo("DELETE", path, nil)
	return err
}
