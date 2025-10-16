package staking

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var shareAbi, _ = abi.JSON(strings.NewReader(`[{"inputs":[{"internalType":"contract ERC20","name":"_asset","type":"address"},{"internalType":"string","name":"_name","type":"string"},{"internalType":"string","name":"_symbol","type":"string"}],"stateMutability":"nonpayable","type":"constructor"},{"anonymous":false,"inputs":[{"indexed":true,"internalType":"address","name":"owner","type":"address"},{"indexed":true,"internalType":"address","name":"spender","type":"address"},{"indexed":false,"internalType":"uint256","name":"amount","type":"uint256"}],"name":"Approval","type":"event"},{"anonymous":false,"inputs":[{"indexed":true,"internalType":"address","name":"caller","type":"address"},{"indexed":true,"internalType":"address","name":"owner","type":"address"},{"indexed":false,"internalType":"uint256","name":"assets","type":"uint256"},{"indexed":false,"internalType":"uint256","name":"shares","type":"uint256"}],"name":"Deposit","type":"event"},{"anonymous":false,"inputs":[{"indexed":true,"internalType":"address","name":"from","type":"address"},{"indexed":true,"internalType":"address","name":"to","type":"address"},{"indexed":false,"internalType":"uint256","name":"amount","type":"uint256"}],"name":"Transfer","type":"event"},{"anonymous":false,"inputs":[{"indexed":true,"internalType":"address","name":"caller","type":"address"},{"indexed":true,"internalType":"address","name":"receiver","type":"address"},{"indexed":true,"internalType":"address","name":"owner","type":"address"},{"indexed":false,"internalType":"uint256","name":"assets","type":"uint256"},{"indexed":false,"internalType":"uint256","name":"shares","type":"uint256"}],"name":"Withdraw","type":"event"},{"inputs":[],"name":"DOMAIN_SEPARATOR","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"","type":"address"},{"internalType":"address","name":"","type":"address"}],"name":"allowance","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"spender","type":"address"},{"internalType":"uint256","name":"amount","type":"uint256"}],"name":"approve","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"asset","outputs":[{"internalType":"contract ERC20","name":"","type":"address"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"","type":"address"}],"name":"balanceOf","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"shares","type":"uint256"}],"name":"convertToAssets","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"assets","type":"uint256"}],"name":"convertToShares","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[],"name":"decimals","outputs":[{"internalType":"uint8","name":"","type":"uint8"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"assets","type":"uint256"},{"internalType":"address","name":"receiver","type":"address"}],"name":"deposit","outputs":[{"internalType":"uint256","name":"shares","type":"uint256"}],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"address","name":"","type":"address"}],"name":"maxDeposit","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"","type":"address"}],"name":"maxMint","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"owner","type":"address"}],"name":"maxRedeem","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"owner","type":"address"}],"name":"maxWithdraw","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"shares","type":"uint256"},{"internalType":"address","name":"receiver","type":"address"}],"name":"mint","outputs":[{"internalType":"uint256","name":"assets","type":"uint256"}],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"name","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"","type":"address"}],"name":"nonces","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"owner","type":"address"},{"internalType":"address","name":"spender","type":"address"},{"internalType":"uint256","name":"value","type":"uint256"},{"internalType":"uint256","name":"deadline","type":"uint256"},{"internalType":"uint8","name":"v","type":"uint8"},{"internalType":"bytes32","name":"r","type":"bytes32"},{"internalType":"bytes32","name":"s","type":"bytes32"}],"name":"permit","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"uint256","name":"assets","type":"uint256"}],"name":"previewDeposit","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"shares","type":"uint256"}],"name":"previewMint","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"shares","type":"uint256"}],"name":"previewRedeem","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"assets","type":"uint256"}],"name":"previewWithdraw","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"uint256","name":"shares","type":"uint256"},{"internalType":"address","name":"receiver","type":"address"},{"internalType":"address","name":"owner","type":"address"}],"name":"redeem","outputs":[{"internalType":"uint256","name":"assets","type":"uint256"}],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"scaling","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[],"name":"symbol","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"},{"inputs":[],"name":"totalAssets","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[],"name":"totalSupply","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"address","name":"to","type":"address"},{"internalType":"uint256","name":"amount","type":"uint256"}],"name":"transfer","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"address","name":"from","type":"address"},{"internalType":"address","name":"to","type":"address"},{"internalType":"uint256","name":"amount","type":"uint256"}],"name":"transferFrom","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"nonpayable","type":"function"},{"inputs":[{"internalType":"uint256","name":"assets","type":"uint256"},{"internalType":"address","name":"receiver","type":"address"},{"internalType":"address","name":"owner","type":"address"}],"name":"withdraw","outputs":[{"internalType":"uint256","name":"shares","type":"uint256"}],"stateMutability":"nonpayable","type":"function"}]
`))

type WiBGTState struct {
}

type WiBGTProtocol struct {
	protocol.BaseStatefulProtocol[WiBGTState]

	asset token.Token
	share token.Token
}

type WiBGTProtocolFactory struct {
	protocol.BaseFactory

	asset    token.Token
	share    token.Token
	protocol protocol.Protocol
}

func (f *WiBGTProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(from) && f.share.Equals(to)) || (f.share.Equals(from) && f.asset.Equals(to)) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

// Calls 方法属于 oethWrapper 结构体
// 该方法返回一个空的 ContractCall 切片
// ContractCall 类型来自 multicall 包，用于封装合约调用
func (p *WiBGTProtocol) Calls() []*multicall.ContractCall {
	// 返回一个空的 ContractCall 指针切片
	return []*multicall.ContractCall{}
}

func NewWiBGTProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, share token.Token) protocol.Factory {
	print("WiBGTProtocolFactory")
	f := &WiBGTProtocolFactory{asset: asset, share: share}
	f.EnsureBaseFactory(ctx, share.Address(), name) //必须加，第二个参数是factory地址

	p := &WiBGTProtocol{asset: asset, share: share}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{share.Address()}, nil)

	p.EnsureBaseProtocol(f, share.Address())
	p.Abi = &shareAbi
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p
	print("WiBGTProtocolFactory end")

	return f
}

func (p *WiBGTProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.share.Equals(t)
}

// compute的标准格式
func (p *WiBGTProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {

	print("compute")
	gas := big.NewInt(100000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		print("output is: ", output)
		// num1 := big.NewInt(1)
		// if p.asset.Equals(to) {
		// 	Withdraw := new(big.Int).Mul(input, num1)
		// 	redeem := new(big.Int).Div(input, num1)
		// 	if Withdraw.Cmp(redeem) >= 1 {
		// 		output = Withdraw
		// 	} else {
		// 		output = redeem
		// 	}
		// } else {
		// 	mint := new(big.Int).Div((new(big.Int).Add(input, new(big.Int).Sub(num1, big.NewInt(1)))), num1)
		// 	deposit := new(big.Int).Mul(input, num1)
		// 	if mint.Cmp(deposit) >= 1 {
		// 		output = mint
		// 	} else {
		// 		output = deposit
		// 	}
		// }
		return output, gas, nil
	}
}

// 这的*trade.CallsBuilder是怎么初始化的？
func (p *WiBGTProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	// num1 := big.NewInt(1)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	owner := b.Request.Caller

	receiver := p.Receiver(b, args)
	var data []byte
	if p.asset.Equals(from) {
		print("mint")
		data, _ = shareAbi.Pack("mint", amount, receiver)

		// mint := new(big.Int).Div((new(big.Int).Add(amount, new(big.Int).Sub(num1, num1))), num1)
		// deposit := new(big.Int).Mul(amount, num1)
		// if mint.Cmp(deposit) >= 1 {
		// 	data, _ = shareAbi.Pack("mint", amount, receiver)
		// } else {
		// 	data, _ = shareAbi.Pack("deposit", amount, receiver)
		// }

	} else {
		print("withdraw")
		data, _ = shareAbi.Pack("withdraw", amount, receiver, owner)

		// Withdraw := new(big.Int).Mul(amount, num1)
		// redeem := new(big.Int).Div(amount, num1)
		// if Withdraw.Cmp(redeem) >= 1 {
		// 	data, _ = shareAbi.Pack("withdraw", amount, receiver, owner)
		// } else {
		// 	data, _ = shareAbi.Pack("redeem", amount, receiver, owner)
		// }

	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}

}
