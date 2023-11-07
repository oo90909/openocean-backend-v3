package storage

type LoadedProtocols struct {
	Ids     []string `json:"protocolIds"`
	Timeout int64    `json:"timeout"`
}

type StoredProtocol struct {
	Id      string `json:"protocolId"`
	Timeout int64  `json:"timeout,omitempty"`
}

type Storage interface {
	FetchProtocols(name string, identifier string) ([]*StoredProtocol, error)

	PersistProtocols(name string, identifier string, protocols *LoadedProtocols) error
}
