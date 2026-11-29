package lk

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"support_bot/internal/pkg/secret"
)

// LDAPConfig настраивает защищённое подключение к Active Directory.
type LDAPConfig struct {
	Servers        []string      `yaml:"servers"`
	Mode           string        `yaml:"mode"`
	CAFile         string        `yaml:"ca_file"`
	BaseDN         string        `yaml:"base_dn"`
	BindDN         string        `yaml:"bind_dn"`
	BindPassword   secret.String `yaml:"bind_password"`
	LoginAttribute string        `yaml:"login_attribute"`
	Timeout        time.Duration `yaml:"timeout"`
}

// Имя атрибута входит в LDAP-фильтр, поэтому разрешён только простой синтаксис.
var ldapAttributeName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)

// Validate запрещает незашифрованное соединение и неполный LDAP-конфиг.
func (c *LDAPConfig) Validate() error {
	var errs []error

	if c.Mode != "ldaps" && c.Mode != "starttls" {
		errs = append(
			errs,
			errors.New("lk.ldap.mode: must be ldaps or starttls"),
		)
	}

	if len(c.Servers) == 0 {
		errs = append(errs, errors.New("lk.ldap.servers: not set"))
	}

	for i, server := range c.Servers {
		if strings.TrimSpace(server) == "" {
			errs = append(errs, fmt.Errorf("lk.ldap.servers[%d]: empty", i))
		}
	}

	if strings.TrimSpace(c.BaseDN) == "" {
		errs = append(errs, errors.New("lk.ldap.base_dn: not set"))
	}

	if strings.TrimSpace(c.BindDN) == "" {
		errs = append(errs, errors.New("lk.ldap.bind_dn: not set"))
	}

	if c.BindPassword == "" {
		errs = append(errs, errors.New("lk.ldap.bind_password: not set"))
	}

	if !ldapAttributeName.MatchString(c.EffectiveLoginAttribute()) {
		errs = append(
			errs,
			errors.New("lk.ldap.login_attribute: invalid attribute name"),
		)
	}

	if c.Timeout < 0 {
		errs = append(errs, errors.New("lk.ldap.timeout: must be positive"))
	}

	return errors.Join(errs...)
}

// EffectiveLoginAttribute выбирает стандартный атрибут входа AD.
func (c *LDAPConfig) EffectiveLoginAttribute() string {
	if c.LoginAttribute == "" {
		return "sAMAccountName"
	}

	return c.LoginAttribute
}

// EffectiveTimeout задаёт общий предел ожидания для перебора серверов.
func (c *LDAPConfig) EffectiveTimeout() time.Duration {
	if c.Timeout == 0 {
		return 5 * time.Second
	}

	return c.Timeout
}
