package storage

import (
	"context"
	"fmt"
	"time"

	"backend.v3/config"
	"backend.v3/constants/chain"
	pb "backend.v3/pkg/storage/proto"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type grpcStorage struct {
	chainId uint64
	c       pb.StorageClient
	timeout time.Duration
	logger  zerolog.Logger
	pc      chan *LoadedProtocols
	tc      chan *Token
}

func (s *grpcStorage) FetchProtocols(_ string, identifier string) ([]*StoredProtocol, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	ps, err := s.c.GetProtocols(ctx, &pb.Identifier{
		ChainId:    &s.chainId,
		Identifier: &identifier,
	})
	if err != nil {
		return nil, err
	}

	p := make([]*StoredProtocol, len(ps.GetIds()))
	for i, id := range ps.GetIds() {
		p[i] = &StoredProtocol{Id: id}
	}
	return p, nil
}

func (s *grpcStorage) PersistProtocols(name string, identifier string, protocols *LoadedProtocols) error {
	if config.Master() {
		protocols.identifier = identifier
		s.pc <- protocols
	}
	return nil
}

func (s *grpcStorage) PersistProtocolsSync(name string, identifier string, protocols *LoadedProtocols) error {
	return s.persistProtocols(identifier, protocols)
}

func (s *grpcStorage) persistProtocols(identifier string, protocols *LoadedProtocols) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.c.SaveProtocols(ctx, &pb.IdentifiableProtocols{
		Identifier: &pb.Identifier{
			ChainId:    &s.chainId,
			Identifier: &identifier,
		},
		Protocols: &pb.Protocols{
			Ids: protocols.Ids,
		},
	})
	return err
}

func (s *grpcStorage) FetchToken(address common.Address) (*Token, error) {
	a := address.Hex()
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	t, err := s.c.GetToken(ctx, &pb.Address{
		ChainId: &s.chainId,
		Address: &a,
	})
	if err != nil {
		return nil, err
	}

	return &Token{
		Address:  t.GetAddress().GetAddress(),
		Decimals: uint8(t.GetDecimals()),
		Symbol:   t.GetSymbol(),
		Name:     t.GetName(),
	}, nil
}

func (s *grpcStorage) PersistToken(t *Token) error {
	if config.Master() {
		s.tc <- t
	}
	return nil
}

func (s *grpcStorage) PersistTokenSync(t *Token) error {
	return s.persistToken(t)
}

func (s *grpcStorage) persistToken(t *Token) error {
	decimals := uint32(t.Decimals)
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.c.SaveToken(ctx, &pb.Token{
		Address: &pb.Address{
			ChainId: &s.chainId,
			Address: &t.Address,
		},
		Decimals: &decimals,
		Symbol:   &t.Symbol,
		Name:     &t.Name,
	})
	return err
}

var grpcStorageInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*grpcStorage, error) {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	conn, err := grpc.NewClient(fmt.Sprintf("%s:%d", config.Global().Storage.GrpcHost, config.Global().Storage.GrpcPort), opts...)
	if err != nil {
		return nil, err
	}

	s := &grpcStorage{
		chainId: uint64(chainId),
		c:       pb.NewStorageClient(conn),
		timeout: time.Second,
		logger:  chainId.Logger().With().Str("scope", "storage").Logger(),
		pc:      make(chan *LoadedProtocols),
		tc:      make(chan *Token),
	}
	if config.Master() {
		go func() {
			for p := range s.pc {
				if err := s.persistProtocols(p.identifier, p); err != nil {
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

func GrpcStorageOfChain(chainId chain.ChainId) Storage {
	return grpcStorageInstances.InstanceOf(chainId)
}
