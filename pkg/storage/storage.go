package storage

import (
	"backend.v3/protocol/name"
)

type LoadedProtocols struct {
	Ids     []string `json:"protocolIds"`
	Timeout int64    `json:"timeout"`
}

type StoredProtocol struct {
	Id      string `json:"protocolId"`
	Timeout int64  `json:"timeout"`
}

type Storage interface {
	FetchProtocols(n name.ProtocolName, identifier string) ([]*StoredProtocol, error)

	PersistProtocols(n name.ProtocolName, identifier string, protocols LoadedProtocols) error
}
