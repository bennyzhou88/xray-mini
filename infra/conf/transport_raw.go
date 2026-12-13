//go:build !xhttp

package conf

// The default build: VLESS over raw. Build with -tags xhttp for XHTTP.

import (
	"github.com/xtls/xray-core/common/errors"
	"google.golang.org/protobuf/proto"
)

const (
	withXHTTP     = false
	vlessProtocol = "tcp"
	vlessMethod   = "raw"
)

type SplitHTTPConfig struct{}

// Build implements Buildable.
func (c *SplitHTTPConfig) Build() (proto.Message, error) {
	return nil, errors.New("XHTTP is not included in this minimal build")
}
