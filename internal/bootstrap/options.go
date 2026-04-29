package bootstrap

import (
	"errors"
	"strings"
)

type Options struct {
	TenantCode        string
	TenantName        string
	DomainKey         string
	DomainName        string
	UserExternalID    string
	UserName          string
	AdminEmail        string
	AdminName         string
	AdminPasswordHash string
	DryRun            bool
}

func DefaultOptions() Options {
	return Options{
		TenantCode:     defaultTenantCode,
		TenantName:     defaultTenantName,
		DomainKey:      defaultDomainKey,
		DomainName:     defaultDomainName,
		UserExternalID: defaultUserExternalID,
		UserName:       defaultUserName,
		AdminEmail:     defaultAdminEmail,
		AdminName:      defaultAdminName,
	}
}

func (o Options) withDefaults() Options {
	result := o
	defaults := DefaultOptions()

	if strings.TrimSpace(result.TenantCode) == "" {
		result.TenantCode = defaults.TenantCode
	}
	if strings.TrimSpace(result.TenantName) == "" {
		result.TenantName = defaults.TenantName
	}
	if strings.TrimSpace(result.DomainKey) == "" {
		result.DomainKey = defaults.DomainKey
	}
	if strings.TrimSpace(result.DomainName) == "" {
		result.DomainName = defaults.DomainName
	}
	if strings.TrimSpace(result.UserExternalID) == "" {
		result.UserExternalID = defaults.UserExternalID
	}
	if strings.TrimSpace(result.UserName) == "" {
		result.UserName = defaults.UserName
	}
	if strings.TrimSpace(result.AdminEmail) == "" {
		result.AdminEmail = defaults.AdminEmail
	}
	if strings.TrimSpace(result.AdminName) == "" {
		result.AdminName = defaults.AdminName
	}

	result.TenantCode = strings.TrimSpace(result.TenantCode)
	result.TenantName = strings.TrimSpace(result.TenantName)
	result.DomainKey = strings.TrimSpace(result.DomainKey)
	result.DomainName = strings.TrimSpace(result.DomainName)
	result.UserExternalID = strings.TrimSpace(result.UserExternalID)
	result.UserName = strings.TrimSpace(result.UserName)
	result.AdminEmail = strings.TrimSpace(strings.ToLower(result.AdminEmail))
	result.AdminName = strings.TrimSpace(result.AdminName)
	result.AdminPasswordHash = strings.TrimSpace(result.AdminPasswordHash)

	return result
}

func (o Options) Validate() error {
	if strings.TrimSpace(o.TenantCode) == "" {
		return errors.New("tenant code is required")
	}
	if strings.TrimSpace(o.TenantName) == "" {
		return errors.New("tenant name is required")
	}
	if strings.TrimSpace(o.DomainKey) == "" {
		return errors.New("domain key is required")
	}
	if strings.TrimSpace(o.DomainName) == "" {
		return errors.New("domain name is required")
	}
	if strings.TrimSpace(o.UserExternalID) == "" {
		return errors.New("user external id is required")
	}
	if strings.TrimSpace(o.AdminEmail) == "" {
		return errors.New("admin email is required")
	}
	if strings.TrimSpace(o.AdminPasswordHash) == "" {
		return errors.New("admin password hash is required for local auth")
	}
	return nil
}

func (o Options) ValidateRollback() error {
	if strings.TrimSpace(o.TenantCode) == "" {
		return errors.New("tenant code is required")
	}
	if strings.TrimSpace(o.DomainKey) == "" {
		return errors.New("domain key is required")
	}
	if strings.TrimSpace(o.UserExternalID) == "" {
		return errors.New("user external id is required")
	}
	if strings.TrimSpace(o.AdminEmail) == "" {
		return errors.New("admin email is required")
	}
	return nil
}
