// This is the same change as caddyserver/caddy#8497, applied at build time
// instead of patching Caddy's source. Equivalent to
// https://github.com/jonaharagon/caddy-build/commit/a86fc28e297f6f22aec8e6fa48afd03cd3135436.
package pqcurves

import (
	"crypto/tls"

	"github.com/caddyserver/caddy/v2/modules/caddytls"
)

func init() {
	caddytls.SupportedCurves["secp256r1mlkem768"] = tls.SecP256r1MLKEM768
	caddytls.SupportedCurves["secp384r1mlkem1024"] = tls.SecP384r1MLKEM1024
}
