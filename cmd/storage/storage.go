package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"path/filepath"
	"slices"
	"strings"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	pb "backend.v3/pkg/storage/proto"
	"github.com/dgraph-io/badger/v4"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type storageServer struct {
	pb.UnimplementedStorageServer

	protocols *cache.LoadableSimpleCache[chain.ChainId, *badger.DB]
	tokens    *cache.LoadableSimpleCache[chain.ChainId, *badger.DB]
}

func (s *storageServer) GetProtocols(_ context.Context, id *pb.Identifier) (*pb.Protocols, error) {
	chainId := chain.ChainId(id.GetChainId())
	db, err := s.protocols.Get(chainId)
	if err != nil {
		return nil, err
	}

	var p pb.Protocols
	return &p, db.View(func(txn *badger.Txn) error {
		if value, err := txn.Get([]byte(id.GetIdentifier())); err != nil && err != badger.ErrKeyNotFound {
			return err
		} else if value != nil {
			return value.Value(func(val []byte) error {
				p.Ids = strings.Split(string(val), ",")
				return nil
			})
		}
		return nil
	})
}

func (s *storageServer) SaveProtocols(_ context.Context, protocols *pb.IdentifiableProtocols) (*pb.Protocols, error) {
	chainId := chain.ChainId(protocols.Identifier.GetChainId())
	db, err := s.protocols.Get(chainId)
	if err != nil {
		return nil, err
	}

	var p pb.Protocols
	return &p, db.Update(func(txn *badger.Txn) error {
		key := []byte(protocols.Identifier.GetIdentifier())
		if value, err := txn.Get(key); err != nil && err != badger.ErrKeyNotFound {
			return err
		} else if value == nil {
			ids := protocols.Protocols.Ids
			p.Ids = ids
			return txn.Set(key, []byte(strings.Join(ids, ",")))
		} else {
			val, err := value.ValueCopy(nil)
			if err != nil {
				return err
			}
			ids := strings.Split(string(val), ",")
			for _, id := range protocols.Protocols.Ids {
				if !slices.Contains(ids, id) {
					ids = append(ids, id)
				}
			}
			p.Ids = ids
			return txn.Set(key, []byte(strings.Join(ids, ",")))
		}
	})
}

type token struct {
	Decimals *uint32 `json:"d"`
	Symbol   *string `json:"s,omitempty"`
	Name     *string `json:"n,omitempty"`
}

func (s *storageServer) GetToken(_ context.Context, address *pb.Address) (*pb.Token, error) {
	chainId := chain.ChainId(address.GetChainId())
	db, err := s.tokens.Get(chainId)
	if err != nil {
		return nil, err
	}

	var t pb.Token
	return &t, db.View(func(txn *badger.Txn) error {
		if value, err := txn.Get([]byte(address.GetAddress())); err != nil && err != badger.ErrKeyNotFound {
			return err
		} else if value != nil {
			return value.Value(func(val []byte) error {
				var pivot token
				err := json.Unmarshal(val, &pivot)
				if err != nil {
					return err
				}
				t.Address = address
				t.Decimals = pivot.Decimals
				t.Symbol = pivot.Symbol
				t.Name = pivot.Name
				return nil
			})
		}
		return nil
	})
}

func (s *storageServer) SaveToken(_ context.Context, t *pb.Token) (*emptypb.Empty, error) {
	chainId := chain.ChainId(t.Address.GetChainId())
	db, err := s.tokens.Get(chainId)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, db.Update(func(txn *badger.Txn) error {
		key := []byte(t.Address.GetAddress())
		value, err := json.Marshal(&token{
			Decimals: t.Decimals,
			Symbol:   t.Symbol,
			Name:     t.Name,
		})
		if err != nil {
			return err
		}
		return txn.Set(key, value)
	})
}

func newStorageServer(path string) *storageServer {
	return &storageServer{
		protocols: cache.NewLoadableSimpleCache(func(chainId chain.ChainId) (*badger.DB, error) {
			option := badger.DefaultOptions(filepath.Join(path, "protocols", fmt.Sprintf("%d", chainId)))
			return badger.Open(option)
		}),
		tokens: cache.NewLoadableSimpleCache(func(chainId chain.ChainId) (*badger.DB, error) {
			option := badger.DefaultOptions(filepath.Join(path, "tokens", fmt.Sprintf("%d", chainId)))
			return badger.Open(option)
		}),
	}
}

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", config.Global().Storage.GrpcPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterStorageServer(grpcServer, newStorageServer(config.Global().Storage.Path))
	grpcServer.Serve(lis)
}
