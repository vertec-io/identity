//go:build !ziti_no_external_key_engines

package certtools

import (
	_ "github.com/openziti/identity/engines/parsec"
	_ "github.com/openziti/identity/engines/pkcs11"
)
