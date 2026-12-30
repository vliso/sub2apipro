//go:build unit

package admin

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestRequiresStepUpForSettingsChangeDiffOnly(t *testing.T) {
	base := &service.SystemSettings{
		SiteName:                  "VSVE",
		TotpEnabled:               true,
		SessionBindingEnabled:     true,
		APIKeyACLTrustForwardedIP: false,
		ForwardedClientIPHeaders:  []string{"X-Forwarded-For"},
		SMTPHost:                  "smtp.example.com",
		SMTPPort:                  465,
		SMTPUseTLS:                true,
		OIDCConnectEnabled:        true,
		OIDCConnectClientID:       "cid",
		OIDCConnectIssuerURL:      "https://idp.example.com",
	}

	// Changing a benign field (site name) must NOT trigger step-up.
	benign := *base
	benign.SiteName = "VSVE Renamed"
	require.False(t, requiresStepUpForSettingsChange(base, &benign, nil))

	// Disabling global TOTP must trigger step-up.
	disableTotp := *base
	disableTotp.TotpEnabled = false
	require.True(t, requiresStepUpForSettingsChange(base, &disableTotp, nil))

	// Disabling session binding must trigger step-up.
	disableBinding := *base
	disableBinding.SessionBindingEnabled = false
	require.True(t, requiresStepUpForSettingsChange(base, &disableBinding, nil))

	// Enabling forwarded IP trust must trigger step-up.
	trustXFF := *base
	trustXFF.APIKeyACLTrustForwardedIP = true
	require.True(t, requiresStepUpForSettingsChange(base, &trustXFF, nil))

	// Changing SMTP host or downgrading TLS must trigger step-up.
	smtpHost := *base
	smtpHost.SMTPHost = "evil.example.com"
	require.True(t, requiresStepUpForSettingsChange(base, &smtpHost, nil))

	smtpTLS := *base
	smtpTLS.SMTPUseTLS = false
	require.True(t, requiresStepUpForSettingsChange(base, &smtpTLS, nil))

	// Changing OIDC issuer URL must trigger step-up.
	oidcIssuer := *base
	oidcIssuer.OIDCConnectIssuerURL = "https://attacker-idp.example.com"
	require.True(t, requiresStepUpForSettingsChange(base, &oidcIssuer, nil))
}
