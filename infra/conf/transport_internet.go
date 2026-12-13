package conf

import (
	"strings"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/transport/internet"
)

type TransportProtocol string

// Build implements Buildable.
func (p TransportProtocol) Build() (string, error) {
	switch strings.ToLower(string(p)) {
	case "raw", "tcp":
		return "tcp", nil
	case "xhttp", "splithttp":
		if withXHTTP {
			return "splithttp", nil
		}
		return "", notIncluded(string(p))
	case "kcp", "mkcp", "grpc", "ws", "websocket", "httpupgrade", "h2", "h3", "http", "quic", "hysteria", "masque", "xdrive":
		return "", notIncluded(string(p))
	default:
		return "", errors.New("Config: unknown transport protocol: ", p)
	}
}

func notIncluded(method string) error {
	return errors.New(`transport "`, method, `" is not included in this minimal build, only "`, vlessMethod, `" is`)
}

// checkVlessTransport keeps VLESS to the one transport this build is made for.
// Local inbounds and direct connections always use raw.
func checkVlessTransport(protocol string, stream *internet.StreamConfig) error {
	if !strings.EqualFold(protocol, "vless") {
		return nil
	}
	if name := stream.GetEffectiveProtocol(); name != vlessProtocol {
		if name == "tcp" {
			name = "raw"
		}
		return notIncluded(name)
	}
	return nil
}

type StreamConfig struct {
	Address           *Address           `json:"address"`
	Port              uint16             `json:"port"`
	Method            *TransportProtocol `json:"method"`
	Network           *TransportProtocol `json:"network"`
	Security          string             `json:"security"`
	FinalMask         *FinalMask         `json:"finalmask"`
	TLSSettings       *TLSConfig         `json:"tlsSettings"`
	REALITYSettings   *REALITYConfig     `json:"realitySettings"`
	RAWSettings       *TCPConfig         `json:"rawSettings"`
	TCPSettings       *TCPConfig         `json:"tcpSettings"`
	XHTTPSettings     *SplitHTTPConfig   `json:"xhttpSettings"`
	SplitHTTPSettings *SplitHTTPConfig   `json:"splithttpSettings"`
	SocketSettings    *SocketConfig      `json:"sockopt"`
}

// Build implements Buildable.
func (c *StreamConfig) Build() (*internet.StreamConfig, error) {
	config := &internet.StreamConfig{
		Port:         uint32(c.Port),
		ProtocolName: "tcp",
	}
	if c.Address != nil {
		config.Address = c.Address.Build()
	}
	if c.Method != nil {
		c.Network = c.Method
	}
	if c.Network != nil {
		protocol, err := c.Network.Build()
		if err != nil {
			return nil, err
		}
		config.ProtocolName = protocol
	}

	switch strings.ToLower(c.Security) {
	case "", "none":
	case "tls":
		tlsSettings := c.TLSSettings
		if tlsSettings == nil {
			tlsSettings = &TLSConfig{}
		}
		ts, err := tlsSettings.Build()
		if err != nil {
			return nil, errors.New("Failed to build TLS config.").Base(err)
		}
		tm := serial.ToTypedMessage(ts)
		config.SecuritySettings = append(config.SecuritySettings, tm)
		config.SecurityType = tm.Type
	case "reality":
		if c.REALITYSettings == nil {
			return nil, errors.New(`REALITY: Empty "realitySettings".`)
		}
		ts, err := c.REALITYSettings.Build()
		if err != nil {
			return nil, errors.New("Failed to build REALITY config.").Base(err)
		}
		tm := serial.ToTypedMessage(ts)
		config.SecuritySettings = append(config.SecuritySettings, tm)
		config.SecurityType = tm.Type
	case "xtls":
		return nil, errors.PrintRemovedFeatureError(`Legacy XTLS`, `xtls-rprx-vision with TLS or REALITY`)
	default:
		return nil, errors.New(`Unknown security "` + c.Security + `".`)
	}

	if c.RAWSettings != nil {
		c.TCPSettings = c.RAWSettings
	}
	if c.TCPSettings != nil {
		ts, err := c.TCPSettings.Build()
		if err != nil {
			return nil, errors.New("Failed to build RAW config.").Base(err)
		}
		config.TransportSettings = append(config.TransportSettings, &internet.TransportConfig{
			ProtocolName: "tcp",
			Settings:     serial.ToTypedMessage(ts),
		})
	}
	if c.XHTTPSettings != nil {
		c.SplitHTTPSettings = c.XHTTPSettings
	}
	if withXHTTP && c.SplitHTTPSettings != nil {
		hs, err := c.SplitHTTPSettings.Build()
		if err != nil {
			return nil, errors.New("Failed to build XHTTP config.").Base(err)
		}
		config.TransportSettings = append(config.TransportSettings, &internet.TransportConfig{
			ProtocolName: "splithttp",
			Settings:     serial.ToTypedMessage(hs),
		})
	}
	if c.SocketSettings != nil {
		ss, err := c.SocketSettings.Build()
		if err != nil {
			return nil, errors.New("Failed to build sockopt.").Base(err)
		}
		config.SocketSettings = ss
	}

	if c.FinalMask != nil {
		for _, mask := range c.FinalMask.Tcp {
			proto, err := mask.Build(true)
			if err != nil {
				return nil, errors.New("failed to build mask with type ", mask.Type).Base(err)
			}
			config.Tcpmasks = append(config.Tcpmasks, serial.ToTypedMessage(proto))
		}
		for _, mask := range c.FinalMask.Udp {
			proto, err := mask.Build(false)
			if err != nil {
				return nil, errors.New("failed to build mask with type ", mask.Type).Base(err)
			}
			config.Udpmasks = append(config.Udpmasks, serial.ToTypedMessage(proto))
		}
	}

	return config, nil
}
