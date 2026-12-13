package conf

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/transport/internet/finalmask/fragment"
	"github.com/xtls/xray-core/transport/internet/finalmask/noise"
	"google.golang.org/protobuf/proto"
)

func PraseByteSlice(data json.RawMessage, typ string) ([]byte, error) {
	switch strings.ToLower(typ) {
	case "", "array":
		if len(data) == 0 {
			return data, nil
		}
		var packet []byte
		if err := json.Unmarshal(data, &packet); err != nil {
			return nil, err
		}
		return packet, nil
	case "str":
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return nil, err
		}
		return []byte(str), nil
	case "hex":
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return nil, err
		}
		return hex.DecodeString(str)
	case "base64":
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return nil, err
		}
		return base64.StdEncoding.DecodeString(str)
	default:
		return nil, errors.New("unknown type")
	}
}

var (
	tcpmaskLoader = NewJSONConfigLoader(ConfigCreatorCache{
		"fragment": func() interface{} { return new(FragmentMask) },
	}, "type", "settings")

	udpmaskLoader = NewJSONConfigLoader(ConfigCreatorCache{
		"noise": func() interface{} { return new(NoiseMask) },
	}, "type", "settings")
)

type FragmentMask struct {
	Packets  string       `json:"packets"`
	Length   Int32Range   `json:"length"`
	Delay    Int32Range   `json:"delay"`
	Lengths  []Int32Range `json:"lengths"`
	Delays   []Int32Range `json:"delays"`
	MaxSplit Int32Range   `json:"maxSplit"`
}

func (c *FragmentMask) Build() (proto.Message, error) {
	config := &fragment.Config{}

	switch strings.ToLower(c.Packets) {
	case "tlshello":
		config.PacketsFrom = 0
		config.PacketsTo = 1
	case "":
		config.PacketsFrom = 0
		config.PacketsTo = 0
	default:
		from, to, err := ParseRangeString(c.Packets)
		if err != nil {
			return nil, errors.New("Invalid PacketsFrom").Base(err)
		}
		config.PacketsFrom = int64(from)
		config.PacketsTo = int64(to)
		if config.PacketsFrom == 0 {
			return nil, errors.New("PacketsFrom can't be 0")
		}
	}

	if len(c.Lengths) > 0 {
		for _, r := range c.Lengths {
			config.LengthsMin = append(config.LengthsMin, int64(r.From))
			config.LengthsMax = append(config.LengthsMax, int64(r.To))
		}
	} else {
		config.LengthsMin = append(config.LengthsMin, int64(c.Length.From))
		config.LengthsMax = append(config.LengthsMax, int64(c.Length.To))
	}

	if config.LengthsMin[len(config.LengthsMin)-1] == 0 {
		return nil, errors.New("last lengths entry min can't be 0")
	}

	if len(c.Delays) > 0 {
		for _, r := range c.Delays {
			config.DelaysMin = append(config.DelaysMin, int64(r.From))
			config.DelaysMax = append(config.DelaysMax, int64(r.To))
		}
	} else {
		config.DelaysMin = append(config.DelaysMin, int64(c.Delay.From))
		config.DelaysMax = append(config.DelaysMax, int64(c.Delay.To))
	}

	config.MaxSplitMin = int64(c.MaxSplit.From)
	config.MaxSplitMax = int64(c.MaxSplit.To)

	return config, nil
}

type NoiseItem struct {
	Rand      Int32Range      `json:"rand"`
	RandRange *Int32Range     `json:"randRange"`
	Type      string          `json:"type"`
	Packet    json.RawMessage `json:"packet"`
	Delay     Int32Range      `json:"delay"`
}

type NoiseMask struct {
	Reset  Int32Range  `json:"reset"`
	Noise  []NoiseItem `json:"noise"`
	Script string      `json:"script"`
}

func (c *NoiseMask) Build() (proto.Message, error) {
	if c.Script != "" {
		return nil, errors.New(`noise "script" is not included in this minimal build`)
	}

	noiseSlice := make([]*noise.Item, 0, len(c.Noise))
	for _, item := range c.Noise {
		if len(item.Packet) > 0 && item.Rand.To > 0 {
			return nil, errors.New("len(item.Packet) > 0 && item.Rand.To > 0")
		}
		if strings.ToLower(item.Type) == "exp" {
			var exp string
			if err := json.Unmarshal(item.Packet, &exp); err != nil {
				return nil, errors.New(`"packet" of noise "type": "exp" must be a string`).Base(err)
			}
			segments, err := parseNoiseExp(exp)
			if err != nil {
				return nil, err
			}
			noiseSlice = append(noiseSlice, &noise.Item{
				Segments: segments,
				DelayMin: int64(item.Delay.From),
				DelayMax: int64(item.Delay.To),
			})
			continue
		}
		if item.RandRange == nil {
			item.RandRange = &Int32Range{From: 0, To: 255}
		}
		if item.RandRange.From < 0 || item.RandRange.To > 255 {
			return nil, errors.New("invalid randRange")
		}
		var err error
		if item.Packet, err = PraseByteSlice(item.Packet, item.Type); err != nil {
			return nil, err
		}
		noiseSlice = append(noiseSlice, &noise.Item{
			RandMin:      int64(item.Rand.From),
			RandMax:      int64(item.Rand.To),
			RandRangeMin: item.RandRange.From,
			RandRangeMax: item.RandRange.To,
			Packet:       item.Packet,
			DelayMin:     int64(item.Delay.From),
			DelayMax:     int64(item.Delay.To),
		})
	}

	return &noise.Config{
		ResetMin: int64(c.Reset.From),
		ResetMax: int64(c.Reset.To),
		Items:    noiseSlice,
	}, nil
}

var noiseExpPattern = regexp.MustCompile(`<\s*([a-z]+)(?:\s+([^>]*?))?\s*>`)

func parseNoiseExp(exp string) ([]*noise.Segment, error) {
	var segments []*noise.Segment
	matches := noiseExpPattern.FindAllStringSubmatchIndex(exp, -1)
	last := 0
	for _, m := range matches {
		if strings.TrimSpace(exp[last:m[0]]) != "" {
			return nil, errors.New("invalid noise exp near ", exp[last:m[0]])
		}
		last = m[1]
		key := exp[m[2]:m[3]]
		arg := ""
		if m[4] >= 0 {
			arg = exp[m[4]:m[5]]
		}
		segment, err := buildNoiseSegment(key, arg)
		if err != nil {
			return nil, err
		}
		segments = append(segments, segment)
	}
	if strings.TrimSpace(exp[last:]) != "" {
		return nil, errors.New("invalid noise exp near ", exp[last:])
	}
	if len(segments) == 0 {
		return nil, errors.New("empty noise exp: ", exp)
	}
	return segments, nil
}

func buildNoiseSegment(key, arg string) (*noise.Segment, error) {
	sizeSegment := func(kind noise.Segment_Kind) (*noise.Segment, error) {
		if arg == "" {
			return nil, errors.New("<", key, "> in noise exp needs a size")
		}
		lo, hi, err := ParseRangeString(arg)
		if err != nil {
			return nil, err
		}
		if lo < 0 || hi < lo || hi > 65535 {
			return nil, errors.New("invalid size in noise exp: ", arg)
		}
		return &noise.Segment{Kind: kind, MinSize: int64(lo), MaxSize: int64(hi)}, nil
	}
	switch key {
	case "b":
		hexStr := strings.TrimPrefix(strings.TrimPrefix(strings.Join(strings.Fields(arg), ""), "0x"), "0X")
		if len(hexStr) == 0 {
			return nil, errors.New("empty bytes in noise exp")
		}
		raw, err := hex.DecodeString(hexStr)
		if err != nil {
			return nil, errors.New("invalid hex in noise exp: ", arg).Base(err)
		}
		return &noise.Segment{Kind: noise.Segment_BYTES, Bytes: raw}, nil
	case "r":
		return sizeSegment(noise.Segment_RANDOM)
	case "rc":
		return sizeSegment(noise.Segment_RANDOM_ASCII)
	case "rd":
		return sizeSegment(noise.Segment_RANDOM_DIGIT)
	case "t":
		if arg != "" {
			return nil, errors.New("<t> in noise exp takes no argument")
		}
		return &noise.Segment{Kind: noise.Segment_TIMESTAMP}, nil
	case "c":
		if arg != "" {
			return nil, errors.New("<c> in noise exp takes no argument")
		}
		return &noise.Segment{Kind: noise.Segment_COUNTER}, nil
	case "n":
		if arg != "" {
			return nil, errors.New("<n> in noise exp takes no argument")
		}
		return &noise.Segment{Kind: noise.Segment_NONCE}, nil
	default:
		return nil, errors.New("unknown <", key, "> in noise exp")
	}
}

type Mask struct {
	Type     string           `json:"type"`
	Settings *json.RawMessage `json:"settings"`
}

func (c *Mask) Build(tcp bool) (proto.Message, error) {
	loader := udpmaskLoader
	if tcp {
		loader = tcpmaskLoader
	}

	settings := []byte("{}")
	if c.Settings != nil {
		settings = ([]byte)(*c.Settings)
	}
	rawConfig, err := loader.LoadWithID(settings, c.Type)
	if err != nil {
		return nil, err
	}
	ts, err := rawConfig.(Buildable).Build()
	if err != nil {
		return nil, err
	}
	return ts, nil
}

type FinalMask struct {
	Tcp []Mask `json:"tcp"`
	Udp []Mask `json:"udp"`
}
