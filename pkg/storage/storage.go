package storage

import (
	"time"

	"backend.v3/protocol/name"
)

type LoadedProtocols struct {
	Ids     []string      `json:"protocolIds"`
	Timeout time.Duration `json:"timeout"`
}

type StoredProtocol struct {
	Id      string        `json:"protocolId"`
	Timeout time.Duration `json:"timeout"`
}

type Storage interface {
	FetchProtocols(n name.ProtocolName, identifier string) ([]*StoredProtocol, error)

	PersistProtocols(n name.ProtocolName, identifier string, protocols LoadedProtocols) error
}
