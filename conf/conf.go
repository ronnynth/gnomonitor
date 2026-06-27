package conf

const (
	DefaultCheckSecond   = 5
	DefaultSigningWindow = 50
	DefaultProtocolName  = "gno"
)

type Gno struct {
	HostName              string   `yaml:"hostname" json:"hostname"`
	ChainName             string   `yaml:"chain_name" json:"chain_name"`
	ProtocolName          string   `yaml:"protocol_name" json:"protocol_name"`
	ChainId               string   `yaml:"chain_id" json:"chain_id"`
	NodeVersion           string   `yaml:"node_version" json:"node_version"`
	HttpURL               string   `yaml:"http_url" json:"http_url"`
	CheckSecond           int      `yaml:"check_second" json:"check_second"`
	SigningWindow         int      `yaml:"signing_window" json:"signing_window"`
	AutoDiscoverValidator bool     `yaml:"auto_discover_validator" json:"auto_discover_validator"`
	ValidatorAddresses    []string `yaml:"validator_addresses" json:"validator_addresses"`
}

func (g *Gno) ApplyDefaults() {
	if g.CheckSecond <= 0 {
		g.CheckSecond = DefaultCheckSecond
	}
	if g.SigningWindow <= 0 {
		g.SigningWindow = DefaultSigningWindow
	}
	if g.ProtocolName == "" {
		g.ProtocolName = DefaultProtocolName
	}
}

type NodeConfig struct {
	Gno []*Gno `yaml:"gno" json:"gno"`
}

func (n *NodeConfig) ApplyDefaults() {
	for _, target := range n.Gno {
		if target != nil {
			target.ApplyDefaults()
		}
	}
}

func (n *NodeConfig) HasTargets() bool {
	return len(n.Gno) > 0
}
