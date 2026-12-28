package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) doJSON(method, path string, body, out interface{}) error {
	res, err := c.newRequestDo(method, path, body)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(res.BodyBytes, out)
}

type NotificationRuleTemplateService service

// NotificationRuleTemplate is one of the notification rules a new user of the
// account starts with. ContactType: 1 email, 2 sms, 3 phone, 4 slack,
// 5 msteams, 6 push, 7 gchat. Urgency: 0 low, 1 high. StartDelay is in minutes.
type NotificationRuleTemplate struct {
	UniqueID    string `json:"unique_id,omitempty"`
	Urgency     int    `json:"urgency"`
	ContactType int    `json:"contact_type"`
	StartDelay  int    `json:"start_delay"`
}

const notificationRuleTemplatesPath = "/api/account/notification-rule-templates/"

func (c *NotificationRuleTemplateService) CreateNotificationRuleTemplate(template *NotificationRuleTemplate) (*NotificationRuleTemplate, error) {
	var t NotificationRuleTemplate
	return &t, c.client.doJSON("POST", notificationRuleTemplatesPath, template, &t)
}

func (c *NotificationRuleTemplateService) GetNotificationRuleTemplate(id string) (*NotificationRuleTemplate, error) {
	var t NotificationRuleTemplate
	return &t, c.client.doJSON("GET", notificationRuleTemplatesPath+id+"/", nil, &t)
}

func (c *NotificationRuleTemplateService) UpdateNotificationRuleTemplate(id string, template *NotificationRuleTemplate) (*NotificationRuleTemplate, error) {
	var t NotificationRuleTemplate
	return &t, c.client.doJSON("PATCH", notificationRuleTemplatesPath+id+"/", template, &t)
}

func (c *NotificationRuleTemplateService) DeleteNotificationRuleTemplate(id string) error {
	return c.client.doJSON("DELETE", notificationRuleTemplatesPath+id+"/", nil, nil)
}

type RestrictedEmailDomainService service

// RestrictedEmailDomain is an email domain the account allows for the kinds of
// email that have their flag set. A domain takes part only while IsEnabled.
type RestrictedEmailDomain struct {
	UniqueID                   string `json:"unique_id,omitempty"`
	Domain                     string `json:"domain"`
	IsEnabled                  bool   `json:"is_enabled"`
	StakeholderCommsRestricted bool   `json:"stakeholder_comms_restricted"`
	OutgoingCommsRestricted    bool   `json:"outgoing_comms_restricted"`
	UserProfileRestricted      bool   `json:"user_profile_restricted"`
	UserInviteRestricted       bool   `json:"user_invite_restricted"`
}

const restrictedEmailDomainsPath = "/api/account/restricted_email_domains/"

func (c *RestrictedEmailDomainService) CreateRestrictedEmailDomain(domain *RestrictedEmailDomain) (*RestrictedEmailDomain, error) {
	var d RestrictedEmailDomain
	return &d, c.client.doJSON("POST", restrictedEmailDomainsPath, domain, &d)
}

func (c *RestrictedEmailDomainService) GetRestrictedEmailDomain(id string) (*RestrictedEmailDomain, error) {
	var d RestrictedEmailDomain
	return &d, c.client.doJSON("GET", restrictedEmailDomainsPath+id+"/", nil, &d)
}

// UpdateRestrictedEmailDomain sends the id in the body as well, as the API expects.
func (c *RestrictedEmailDomainService) UpdateRestrictedEmailDomain(id string, domain *RestrictedEmailDomain) (*RestrictedEmailDomain, error) {
	body := *domain
	body.UniqueID = id
	var d RestrictedEmailDomain
	return &d, c.client.doJSON("PATCH", restrictedEmailDomainsPath+id+"/", body, &d)
}

func (c *RestrictedEmailDomainService) DeleteRestrictedEmailDomain(id string) error {
	return c.client.doJSON("DELETE", restrictedEmailDomainsPath+id+"/", nil, nil)
}

type TeamStakeholderTemplateService service

type TeamStakeholderTemplate struct {
	UniqueID string `json:"unique_id,omitempty"`
	Title    string `json:"title"`
	Subject  string `json:"subject"`
	Template string `json:"template"`
}

func teamStakeholderTemplatesPath(team string) string {
	return fmt.Sprintf("/api/account/teams/%s/custom_stakeholder/", team)
}

func (c *TeamStakeholderTemplateService) CreateTeamStakeholderTemplate(team string, template *TeamStakeholderTemplate) (*TeamStakeholderTemplate, error) {
	var t TeamStakeholderTemplate
	return &t, c.client.doJSON("POST", teamStakeholderTemplatesPath(team), template, &t)
}

func (c *TeamStakeholderTemplateService) GetTeamStakeholderTemplate(team, id string) (*TeamStakeholderTemplate, error) {
	var t TeamStakeholderTemplate
	return &t, c.client.doJSON("GET", teamStakeholderTemplatesPath(team)+id+"/", nil, &t)
}

func (c *TeamStakeholderTemplateService) UpdateTeamStakeholderTemplate(team, id string, template *TeamStakeholderTemplate) (*TeamStakeholderTemplate, error) {
	var t TeamStakeholderTemplate
	return &t, c.client.doJSON("PATCH", teamStakeholderTemplatesPath(team)+id+"/", template, &t)
}

func (c *TeamStakeholderTemplateService) DeleteTeamStakeholderTemplate(team, id string) error {
	return c.client.doJSON("DELETE", teamStakeholderTemplatesPath(team)+id+"/", nil, nil)
}

type PostmortemService service

const (
	PostmortemFieldString  = 0
	PostmortemFieldBoolean = 1
	PostmortemFieldInteger = 2
	PostmortemFieldDate    = 3
)

type PostmortemField struct {
	UniqueID      string `json:"unique_id,omitempty"`
	FieldName     string `json:"field_name"`
	FieldType     int    `json:"field_type"`
	MaxCharacters int    `json:"max_characters"`
}

const postmortemFieldsPath = "/api/postmortem/account_level_field/"

func (c *PostmortemService) CreatePostmortemField(field *PostmortemField) (*PostmortemField, error) {
	var f PostmortemField
	return &f, c.client.doJSON("POST", postmortemFieldsPath, field, &f)
}

func (c *PostmortemService) GetPostmortemFields() ([]PostmortemField, error) {
	var all []PostmortemField
	err := c.client.getAll(postmortemFieldsPath, func(results []byte) error {
		var page []PostmortemField
		if err := json.Unmarshal(results, &page); err != nil {
			return err
		}
		all = append(all, page...)
		return nil
	})
	return all, err
}

// GetPostmortemField reads the field through the list endpoint. A missing id
// yields a 404 error.
func (c *PostmortemService) GetPostmortemField(id string) (*PostmortemField, error) {
	fields, err := c.GetPostmortemFields()
	if err != nil {
		return nil, err
	}
	for i := range fields {
		if fields[i].UniqueID == id {
			return &fields[i], nil
		}
	}
	return nil, &Error{Code: http.StatusNotFound, Message: fmt.Sprintf("postmortem field %s not found", id)}
}

func (c *PostmortemService) UpdatePostmortemField(id string, field *PostmortemField) (*PostmortemField, error) {
	var f PostmortemField
	return &f, c.client.doJSON("PATCH", postmortemFieldsPath+id+"/", field, &f)
}

func (c *PostmortemService) DeletePostmortemField(id string) error {
	return c.client.doJSON("DELETE", postmortemFieldsPath+id+"/", nil, nil)
}

// TeamRequiredPostmortemField marks a PostmortemField (Field is its
// unique_id) as required in the postmortems of a team.
type TeamRequiredPostmortemField struct {
	UniqueID string `json:"unique_id,omitempty"`
	Field    string `json:"custom_pm_template"`
}

func teamRequiredPostmortemFieldsPath(team string) string {
	return fmt.Sprintf("/api/account/teams/%s/team_required_field/", team)
}

func (c *PostmortemService) CreateTeamRequiredPostmortemField(team, field string) (*TeamRequiredPostmortemField, error) {
	var r TeamRequiredPostmortemField
	return &r, c.client.doJSON("POST", teamRequiredPostmortemFieldsPath(team), TeamRequiredPostmortemField{Field: field}, &r)
}

func (c *PostmortemService) GetTeamRequiredPostmortemFields(team string) ([]TeamRequiredPostmortemField, error) {
	var all []TeamRequiredPostmortemField
	err := c.client.getAll(teamRequiredPostmortemFieldsPath(team), func(results []byte) error {
		var page []TeamRequiredPostmortemField
		if err := json.Unmarshal(results, &page); err != nil {
			return err
		}
		all = append(all, page...)
		return nil
	})
	return all, err
}

// GetTeamRequiredPostmortemField reads the requirement through the list
// endpoint. A missing id yields a 404 error.
func (c *PostmortemService) GetTeamRequiredPostmortemField(team, id string) (*TeamRequiredPostmortemField, error) {
	required, err := c.GetTeamRequiredPostmortemFields(team)
	if err != nil {
		return nil, err
	}
	for i := range required {
		if required[i].UniqueID == id {
			return &required[i], nil
		}
	}
	return nil, &Error{Code: http.StatusNotFound, Message: fmt.Sprintf("required postmortem field %s not found", id)}
}

// DeleteTeamRequiredPostmortemField takes the unique_id of the
// PostmortemField, not the unique_id of the requirement.
func (c *PostmortemService) DeleteTeamRequiredPostmortemField(team, field string) error {
	return c.client.doJSON("DELETE", teamRequiredPostmortemFieldsPath(team)+field+"/", nil, nil)
}

type PostmortemTemplate struct {
	UniqueID string `json:"unique_id,omitempty"`
	Title    string `json:"title"`
	Template string `json:"template"`
	IsActive bool   `json:"is_active"`
}

func postmortemTemplatesPath(team string) string {
	return fmt.Sprintf("/api/account/teams/%s/custom_postmortem/", team)
}

func (c *PostmortemService) CreatePostmortemTemplate(team string, template *PostmortemTemplate) (*PostmortemTemplate, error) {
	var t PostmortemTemplate
	return &t, c.client.doJSON("POST", postmortemTemplatesPath(team), template, &t)
}

func (c *PostmortemService) GetPostmortemTemplate(team, id string) (*PostmortemTemplate, error) {
	var t PostmortemTemplate
	return &t, c.client.doJSON("GET", postmortemTemplatesPath(team)+id+"/", nil, &t)
}

func (c *PostmortemService) UpdatePostmortemTemplate(team, id string, template *PostmortemTemplate) (*PostmortemTemplate, error) {
	var t PostmortemTemplate
	return &t, c.client.doJSON("PATCH", postmortemTemplatesPath(team)+id+"/", template, &t)
}

func (c *PostmortemService) DeletePostmortemTemplate(team, id string) error {
	return c.client.doJSON("DELETE", postmortemTemplatesPath(team)+id+"/", nil, nil)
}
