package measurexlite

//
// Support for using utls
//

import (
	"github.com/ooni/probe-engine/pkg/model"
	utls "github.com/refraction-networking/utls"
)

// NewTLSHandshakerUTLS is equivalent to netxlite.Netx.NewTLSHandshakerUTLS
// except that it returns a model.TLSHandshaker that uses this trace.
func (tx *Trace) NewTLSHandshakerUTLS(dl model.DebugLogger, id *utls.ClientHelloID) model.TLSHandshaker {
	return &tlsHandshakerTrace{
		thx: tx.Netx.NewTLSHandshakerUTLS(dl, id),
		tx:  tx,
	}
}
