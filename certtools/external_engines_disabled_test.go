//go:build ziti_no_external_key_engines

package certtools

import (
	"net/url"
	"strings"
	"testing"
)

func TestExternalKeyEngineIsNotRegistered(t *testing.T) {
	for _, engine := range []string{"parsec", "pkcs11"} {
		_, err := LoadEngineKey(engine, &url.URL{Scheme: engine})
		if err == nil || !strings.Contains(err.Error(), "is not supported") {
			t.Fatalf("LoadEngineKey(%q) error = %v, want unsupported engine error", engine, err)
		}
	}
}
