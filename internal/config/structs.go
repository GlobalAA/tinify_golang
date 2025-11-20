package config

type Config struct {
	Dir          string   `json:"dir"`
	Tokens       []string `json:"tokens"`
	MaxPeerToken int      `json:"max_peer_token"`
}
