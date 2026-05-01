package builder

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ivanzzeth/ethsig"
	"github.com/ivanzzeth/ethsig/eip712"
	"github.com/ivanzzeth/polymarket-go-order-utils/v2/pkg/model"
	"github.com/ivanzzeth/polymarket-go-order-utils/v2/pkg/utils"
)

type ExchangeOrderBuilderV2Impl struct {
	chainId       *big.Int
	saltGenerator func() int64
}

var _ ExchangeOrderBuilderV2 = (*ExchangeOrderBuilderV2Impl)(nil)

func NewExchangeOrderBuilderV2Impl(chainId *big.Int, saltGenerator func() int64) *ExchangeOrderBuilderV2Impl {
	if saltGenerator == nil {
		saltGenerator = utils.GenerateRandomSalt
	}
	return &ExchangeOrderBuilderV2Impl{
		chainId:       chainId,
		saltGenerator: saltGenerator,
	}
}

func (e *ExchangeOrderBuilderV2Impl) BuildSignedOrderV2(s Signer, orderData *model.OrderDataV2, contract model.VerifyingContract) (*model.SignedOrderV2, error) {
	order, err := e.BuildOrderV2(orderData)
	if err != nil {
		return nil, err
	}

	signature, err := e.BuildOrderSignatureV2(s, order, contract)
	if err != nil {
		return nil, err
	}

	orderHash, err := e.BuildOrderHashV2(order, contract)
	if err != nil {
		return nil, err
	}

	ok, err := ethsig.ValidateSignature(order.Signer, orderHash, signature)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("signature error")
	}

	return &model.SignedOrderV2{
		OrderV2:   *order,
		Signature: signature,
		OrderHash: orderHash,
	}, nil
}

func (e *ExchangeOrderBuilderV2Impl) BuildOrderV2(orderData *model.OrderDataV2) (*model.OrderV2, error) {
	var signer common.Address
	if orderData.Signer == "" {
		signer = common.HexToAddress(orderData.Maker)
	} else {
		signer = common.HexToAddress(orderData.Signer)
	}

	var ok bool

	var tokenId *big.Int
	if tokenId, ok = new(big.Int).SetString(orderData.TokenId, 10); !ok {
		return nil, fmt.Errorf("can't parse TokenId: %s as valid *big.Int", orderData.TokenId)
	}

	var makerAmount *big.Int
	if makerAmount, ok = new(big.Int).SetString(orderData.MakerAmount, 10); !ok {
		return nil, fmt.Errorf("can't parse MakerAmount: %s as valid *big.Int", orderData.MakerAmount)
	}

	var takerAmount *big.Int
	if takerAmount, ok = new(big.Int).SetString(orderData.TakerAmount, 10); !ok {
		return nil, fmt.Errorf("can't parse TakerAmount: %s as valid *big.Int", orderData.TakerAmount)
	}

	var timestamp *big.Int
	if orderData.Timestamp == "" {
		orderData.Timestamp = "0"
	}
	if timestamp, ok = new(big.Int).SetString(orderData.Timestamp, 10); !ok {
		return nil, fmt.Errorf("can't parse Timestamp: %s as valid *big.Int", orderData.Timestamp)
	}

	var expiration *big.Int
	if orderData.Expiration == "" {
		orderData.Expiration = "0"
	}
	if expiration, ok = new(big.Int).SetString(orderData.Expiration, 10); !ok {
		return nil, fmt.Errorf("can't parse Expiration: %s as valid *big.Int", orderData.Expiration)
	}

	metadata := common.Hash{}
	if orderData.Metadata != "" {
		metadata = common.HexToHash(orderData.Metadata)
	}

	builder := common.Hash{}
	if orderData.Builder != "" {
		builder = common.HexToHash(orderData.Builder)
	}

	return &model.OrderV2{
		Salt:          new(big.Int).SetInt64(e.saltGenerator()),
		Maker:         common.HexToAddress(orderData.Maker),
		Signer:        signer,
		TokenId:       tokenId,
		MakerAmount:   makerAmount,
		TakerAmount:   takerAmount,
		Side:          new(big.Int).SetInt64(int64(orderData.Side)),
		SignatureType:  new(big.Int).SetInt64(int64(orderData.SignatureType)),
		Timestamp:     timestamp,
		Metadata:      metadata,
		Builder:       builder,
		Expiration:    expiration,
	}, nil
}

func (e *ExchangeOrderBuilderV2Impl) buildV2TypedData(order *model.OrderV2, contract model.VerifyingContract) (eip712.TypedData, error) {
	verifyingContract, err := utils.GetVerifyingContractAddress(e.chainId, contract)
	if err != nil {
		return eip712.TypedData{}, err
	}

	return eip712.TypedData{
		Types: eip712.Types{
			"EIP712Domain": []eip712.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"Order": []eip712.Type{
				{Name: "salt", Type: "uint256"},
				{Name: "maker", Type: "address"},
				{Name: "signer", Type: "address"},
				{Name: "tokenId", Type: "uint256"},
				{Name: "makerAmount", Type: "uint256"},
				{Name: "takerAmount", Type: "uint256"},
				{Name: "side", Type: "uint8"},
				{Name: "signatureType", Type: "uint8"},
				{Name: "timestamp", Type: "uint256"},
				{Name: "metadata", Type: "bytes32"},
				{Name: "builder", Type: "bytes32"},
			},
		},
		PrimaryType: "Order",
		Domain: eip712.TypedDataDomain{
			Name:              "Polymarket CTF Exchange",
			Version:           "2",
			ChainId:           e.chainId.String(),
			VerifyingContract: verifyingContract.Hex(),
		},
		Message: eip712.TypedDataMessage{
			"salt":          order.Salt.String(),
			"maker":         order.Maker.Hex(),
			"signer":        order.Signer.Hex(),
			"tokenId":       order.TokenId.String(),
			"makerAmount":   order.MakerAmount.String(),
			"takerAmount":   order.TakerAmount.String(),
			"side":          fmt.Sprintf("%d", order.Side.Uint64()),
			"signatureType": fmt.Sprintf("%d", order.SignatureType.Uint64()),
			"timestamp":     order.Timestamp.String(),
			"metadata":      order.Metadata.Hex(),
			"builder":       order.Builder.Hex(),
		},
	}, nil
}

func (e *ExchangeOrderBuilderV2Impl) BuildOrderHashV2(order *model.OrderV2, contract model.VerifyingContract) (model.OrderHash, error) {
	typedData, err := e.buildV2TypedData(order, contract)
	if err != nil {
		return common.Hash{}, err
	}

	domainSeparator, err := typedData.HashStruct("EIP712Domain", typedData.Domain.Map())
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to hash domain: %w", err)
	}

	typedDataHash, err := typedData.HashStruct(typedData.PrimaryType, typedData.Message)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to hash message: %w", err)
	}

	rawData := []byte(fmt.Sprintf("\x19\x01%s%s", string(domainSeparator), string(typedDataHash)))
	orderHash := crypto.Keccak256Hash(rawData)

	return orderHash, nil
}

func (e *ExchangeOrderBuilderV2Impl) BuildOrderSignatureV2(s Signer, order *model.OrderV2, contract model.VerifyingContract) (model.OrderSignature, error) {
	typedData, err := e.buildV2TypedData(order, contract)
	if err != nil {
		return nil, err
	}

	// Note: Unlike TypeScript (Viem/Ethers), Go ethsig requires EIP712Domain in types
	// TypeScript libraries have EIP712Domain built-in, so they delete it from user-provided types
	// Go implementation needs it explicitly for domain hashing
	signature, err := s.SignTypedData(typedData)
	if err != nil {
		return nil, err
	}

	return signature, nil
}
