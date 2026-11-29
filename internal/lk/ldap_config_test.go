package lk_test

import (
	"testing"
	"time"

	"support_bot/internal/lk"

	"github.com/stretchr/testify/require"
)

// TestLDAPConfigValidate проверяет запрет plain и обязательные поля.
func TestLDAPConfigValidate(t *testing.T) {
	valid := lk.LDAPConfig{
		Servers:      []string{"ad.example.com:636"},
		Mode:         "ldaps",
		BaseDN:       "dc=example,dc=com",
		BindDN:       "cn=svc,dc=example,dc=com",
		BindPassword: "secret",
	}
	require.NoError(t, valid.Validate())
	require.Equal(t, "sAMAccountName", valid.EffectiveLoginAttribute())
	require.Equal(t, 5*time.Second, valid.EffectiveTimeout())

	valid.LoginAttribute = "uid)(objectClass=*"
	require.ErrorContains(t, valid.Validate(), "lk.ldap.login_attribute")

	valid.LoginAttribute = ""
	valid.Mode = "plain"
	require.ErrorContains(t, valid.Validate(), "lk.ldap.mode")
	require.ErrorContains(
		t,
		(&lk.Config{LDAP: &valid}).Validate(),
		"lk.ldap.mode",
	)
}
