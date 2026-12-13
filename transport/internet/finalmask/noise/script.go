package noise

import (
	"time"

	"github.com/xtls/xray-core/common/errors"
)

// scriptEngine is a stub: Lua scripts are not included in this minimal build.
type scriptEngine struct{}

type scriptPacket struct {
	packet []byte
	delay  time.Duration
}

var errNoScript = errors.New("noise script is not included in this minimal build")

func (c *Config) engine() (*scriptEngine, error) { return nil, errNoScript }

func (*scriptEngine) packets(string, []scriptPacket) ([]scriptPacket, error) {
	return nil, errNoScript
}
