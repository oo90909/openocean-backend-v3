package storage

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"time"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rs/zerolog"
)

var client *http.Client

type serviceStorage struct {
	chainId chain.ChainId
	c       *http.Client
	base    *url.URL
	logger  zerolog.Logger
	pc      chan *LoadedProtocols
	tc      chan *Token
}

func (s *serviceStorage) FetchProtocols(name string, identifier string) ([]*StoredProtocol, error) {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-protocol")
	q := u.Query()
	q.Set("name", name)
	q.Set("identifier", identifier)
	u.RawQuery = q.Encode()
	res, err := s.c.Get(u.String())
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var p []*StoredProtocol
	err = json.Unmarshal(data, &p)
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (s *serviceStorage) PersistProtocols(name string, identifier string, protocols *LoadedProtocols) error {
	if config.Master() {
		protocols.name = name
		protocols.identifier = identifier
		s.pc <- protocols
	}
	return nil
}

func (s *serviceStorage) persistProtocols(name string, identifier string, protocols *LoadedProtocols) error {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-protocol")
	q := u.Query()
	q.Set("name", name)
	q.Set("identifier", identifier)
	u.RawQuery = q.Encode()
	data, _ := json.Marshal(protocols)
	_, err := s.c.Post(u.String(), "application/json", bytes.NewReader(data))
	return err
}

func (s *serviceStorage) FetchToken(address common.Address) (*Token, error) {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-token")
	q := u.Query()
	q.Set("address", address.Hex())
	u.RawQuery = q.Encode()
	res, err := s.c.Get(u.String())
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var t Token
	err = json.Unmarshal(data, &t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *serviceStorage) PersistToken(t *Token) error {
	if config.Master() {
		s.tc <- t
	}
	return nil
}

func (s *serviceStorage) persistToken(t *Token) error {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-token")
	data, _ := json.Marshal(t)
	_, err := s.c.Post(u.String(), "application/json", bytes.NewReader(data))
	return err
}

var serviceStorageInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*serviceStorage, error) {
	s := &serviceStorage{
		chainId: chainId,
		c:       client,
		base:    config.StorageServer(),
		logger:  chainId.Logger().With().Str("scope", "storage").Logger(),
		pc:      make(chan *LoadedProtocols),
		tc:      make(chan *Token),
	}
	if config.Master() {
		go func() {
			for p := range s.pc {
				if err := s.persistProtocols(p.name, p.identifier, p); err != nil {
					s.logger.Error().Str("protocol", p.name).Str("identifier", p.identifier).Err(err).Msg("failed to persist protocol")
				}
			}
		}()
		go func() {
			for t := range s.tc {
				if err := s.persistToken(t); err != nil {
					s.logger.Error().Str("token", t.Address).Err(err).Msg("failed to persist token")
				}
			}
		}()
	}
	return s, nil
})

func ServiceStorageOfChain(chainId chain.ChainId) Storage {
	return serviceStorageInstances.InstanceOf(chainId)
}

func init() {
	client = &http.Client{
		Transport: &http.Transport{
			MaxConnsPerHost:     runtime.NumCPU() * 2,
			MaxIdleConnsPerHost: runtime.NumCPU() / 2,
		},
		Timeout: time.Second,
	}
}
