//go:build !server

package reality

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
)

// Stand-ins for server.go. infra/conf refuses REALITY inbounds in this build, so they are never used.

type ServerConfig struct{}

type Conn struct {
	net.Conn
}

func (c *Conn) NetConn() net.Conn {
	return c.Conn
}

func Server(c net.Conn, config *ServerConfig) (net.Conn, error) {
	c.Close()
	return nil, errors.New("REALITY server is not included in this client-only build")
}

func DetectPostHandshakeRecordsLens(config *ServerConfig) {}

func (c *Config) GetREALITYConfig() *ServerConfig {
	return &ServerConfig{}
}
