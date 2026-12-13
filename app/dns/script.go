package dns

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/features/dns"
)

// scriptEngine is a stub: Lua scripts are not included in this minimal build.
type scriptEngine struct{}

var errNoScript = errors.New("DNS script is not included in this minimal build")

func newScriptEngine(string) (*scriptEngine, error) { return nil, errNoScript }

func (*scriptEngine) start(*DNS) error { return errNoScript }

func (*scriptEngine) close() {}

func (*scriptEngine) query(string, dns.IPOption) ([]net.IP, uint32, error) {
	return nil, 0, errNoScript
}
