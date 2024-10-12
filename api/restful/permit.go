package restful

import (
	"errors"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"backend.v3/api"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gin-gonic/gin"
)

func permit2Handler(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			c.AbortWithStatus(http.StatusBadRequest)
		}
	}()

	request, err := buildPermit2Request(c)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	hash, err := request.Hash()
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	permit, err := request.Permit()
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusOK, api.Permit2{
		ChainId:  request.ChainId,
		Deadline: request.Deadline.Int64(),
		Hash:     hexutil.Encode(hash),
		Permit:   hexutil.Encode(permit),
	})
}

func buildPermit2Request(c *gin.Context) (request api.Permit2Request, err error) {
	request.ChainId, err = chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(request.ChainId)
	request.Token, err = tl.Locate(common.HexToAddress(c.Query("token")))
	if err != nil {
		return
	}

	amount, ok := new(big.Int).SetString(c.Query("amount"), 10)
	if !ok || amount.Cmp(constants.BigZero) <= 0 {
		err = errors.New("invalid amount")
		return
	}
	request.Amount = amount

	nonce, ok := new(big.Int).SetString(c.Query("nonce"), 10)
	if !ok || nonce.Cmp(constants.BigZero) < 0 {
		err = errors.New("invalid nonce")
		return
	}
	request.Nonce = nonce

	deadline, _ := strconv.Atoi(c.Query("deadline"))
	if deadline <= 0 {
		deadline = int(time.Now().Add(30 * time.Second).Unix())
	}
	request.Deadline = big.NewInt(int64(deadline))

	request.Owner = common.HexToAddress(c.Query("owner"))
	request.Signature = c.Query("sig")
	if request.Signature != "" && request.Owner == constants.ZeroAddress {
		err = errors.New("invalid owner")
		return
	}
	return
}
