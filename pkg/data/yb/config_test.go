package yb_test

import (
	"reflect"
	"testing"

	"github.com/activatedio/datainfra-yb/pkg/data/yb"
	"github.com/stretchr/testify/assert"
)

// TestConfigTLSKeys: the TLS settings are pinned to the spellings
// datagorm.Config's untagged fields bind under cs (sslmode, sslrootCert), so
// a config written for either backend reads the same, and they reach the
// gorm configuration NewDB opens.
func TestConfigTLSKeys(t *testing.T) {

	typ := reflect.TypeOf(yb.Config{})
	for field, key := range map[string]string{"SSLMode": "sslmode", "SSLRootCert": "sslrootCert", "EnableSQLLogging": "enableSqllogging"} {
		f, ok := typ.FieldByName(field)
		if assert.True(t, ok, field) {
			assert.Equal(t, key, f.Tag.Get("key"), field)
		}
	}

	g := yb.NewGormConfig(&yb.Config{Hosts: []string{"a", "b"}, SSLMode: "verify-full", SSLRootCert: "/etc/yb/ca.crt"})
	assert.Equal(t, "verify-full", g.SSLMode)
	assert.Equal(t, "/etc/yb/ca.crt", g.SSLRootCert)
	assert.Equal(t, "a,b", g.Host)

	unset := yb.NewGormConfig(&yb.Config{Hosts: []string{"a"}})
	assert.Empty(t, unset.SSLMode, "unset is the driver default")
	assert.Empty(t, unset.SSLRootCert)
}
