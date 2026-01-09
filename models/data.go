package models

type Server struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Host     string `json:"host"`
	Port     int    `json:"port"`     // Default 22
	AuthType string `json:"authType"` // "password" or "key"
	Password string `json:"password,omitempty"`
	KeyPath  string `json:"keyPath,omitempty"`
}

type ForwardConfig struct {
	ID         string `json:"id"`
	ServerID   string `json:"serverId"`
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
	Active     bool   `json:"-"` // runtime state, not saved? or maybe saved if we want to auto-connect? Let's say runtime for now.
}
