package gcp

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

type gcpConfig struct {
	Project                   *string  `hcl:"project"`
	Credentials               *string  `hcl:"credentials"`
	ImpersonateAccessToken    *string  `hcl:"impersonate_access_token"`
	ImpersonateServiceAccount *string  `hcl:"impersonate_service_account"`
	QuotaProject              *string  `hcl:"quota_project,optional"`
	IgnoreErrorMessages       []string `hcl:"ignore_error_messages,optional"`
	IgnoreErrorCodes          []string `hcl:"ignore_error_codes,optional"`

	// IncludeStandardImageProjects controls whether gcp_compute_image fans out to Google's
	// public/standard image projects (debian-cloud, ubuntu-os-cloud, windows-cloud, ...).
	// Upstream default behavior includes them (~15k public images). Set to false to list only
	// the connection's own project (+ any source_project qual) — far faster and the right scope
	// for asset inventory, where public images are noise. Defaults to true (upstream) when unset.
	IncludeStandardImageProjects *bool `hcl:"include_standard_image_projects,optional"`
}

func ConfigInstance() interface{} {
	return &gcpConfig{}
}

// GetConfig :: retrieve and cast connection config from query data
func GetConfig(connection *plugin.Connection) gcpConfig {
	if connection == nil {
		return gcpConfig{}
	}
	raw := connection.GetConfig()
	if raw == nil {
		return gcpConfig{}
	}
	config, _ := raw.(gcpConfig)
	return config
}
