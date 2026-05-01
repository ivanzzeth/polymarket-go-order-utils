package builder

import (
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ivanzzeth/ethsig"
	"github.com/ivanzzeth/polymarket-go-order-utils/v2/pkg/model"
	"github.com/stretchr/testify/assert"
)

var (
	v2Salt      = int64(479249096354)
	v2Timestamp = "1000000"
)

func TestV2BuildOrder(t *testing.T) {
	builder := NewExchangeOrderBuilderV2Impl(chainId, nil)

	order, err := builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	})
	assert.NoError(t, err)
	assert.NotNil(t, order)

	assert.True(t, order.Salt.Int64() > 0)
	assert.Equal(t, signerAddress, order.Maker)
	assert.Equal(t, signerAddress, order.Signer)
	assert.Equal(t, "1234", order.TokenId.String())
	assert.Equal(t, "100000000", order.MakerAmount.String())
	assert.Equal(t, "50000000", order.TakerAmount.String())
	assert.Equal(t, "0", order.Side.String())
	assert.Equal(t, "0", order.SignatureType.String())
	assert.Equal(t, v2Timestamp, order.Timestamp.String())
	assert.Equal(t, common.Hash{}, order.Metadata)
	assert.Equal(t, common.Hash{}, order.Builder)
	assert.Equal(t, "0", order.Expiration.String())

	// specific salt
	builder = NewExchangeOrderBuilderV2Impl(chainId, func() int64 { return v2Salt })

	order, err = builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	})
	assert.NoError(t, err)
	assert.NotNil(t, order)

	assert.Equal(t, v2Salt, order.Salt.Int64())
	assert.Equal(t, signerAddress, order.Maker)
	assert.Equal(t, signerAddress, order.Signer)
	assert.Equal(t, "1234", order.TokenId.String())
	assert.Equal(t, "100000000", order.MakerAmount.String())
	assert.Equal(t, "50000000", order.TakerAmount.String())
	assert.Equal(t, "0", order.Side.String())
	assert.Equal(t, "0", order.SignatureType.String())
	assert.Equal(t, v2Timestamp, order.Timestamp.String())
	assert.Equal(t, common.Hash{}, order.Metadata)
	assert.Equal(t, common.Hash{}, order.Builder)
	assert.Equal(t, "0", order.Expiration.String())
}

func TestV2BuildOrderHash(t *testing.T) {
	// CTFExchange - specific salt
	builder := NewExchangeOrderBuilderV2Impl(chainId, func() int64 { return v2Salt })

	order, err := builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	})
	assert.NoError(t, err)

	orderHash, err := builder.BuildOrderHashV2(order, model.CTFExchange)
	assert.NoError(t, err)

	expectedHash := common.HexToHash("0x0764a25ff84f781d5df3f301e6a9ee92a01e747a2d06746a2fa78140001b85a2")
	assert.Equal(t, expectedHash.String(), orderHash.String())

	// NegRiskCTFExchange - specific salt
	order, err = builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	})
	assert.NoError(t, err)

	orderHash, err = builder.BuildOrderHashV2(order, model.NegRiskCTFExchange)
	assert.NoError(t, err)

	expectedHash = common.HexToHash("0xf84736911c84fe613897c3881e6437eec874309381e28fbe277bda5a11821a4f")
	assert.Equal(t, expectedHash.String(), orderHash.String())
}

func TestV2BuildOrderSignature(t *testing.T) {
	ethSigner := ethsig.NewEthPrivateKeySigner(privateKey)

	// CTFExchange - specific salt
	builder := NewExchangeOrderBuilderV2Impl(chainId, func() int64 { return v2Salt })

	order, err := builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	})
	assert.NoError(t, err)

	orderSignature, err := builder.BuildOrderSignatureV2(ethSigner, order, model.CTFExchange)
	assert.NoError(t, err)
	assert.NotNil(t, orderSignature)

	expectedSignature := "21b9805a44254d4f45e7803a661255546ee63c0cb10736170702aca3579a5dbc1636f43afc512a06dddc8710179b5fde2fa6d7331f27a7c42243167300f745ad1c"
	assert.Equal(t, expectedSignature, common.Bytes2Hex(orderSignature))

	// NegRiskCTFExchange - specific salt
	order, err = builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	})
	assert.NoError(t, err)

	orderSignature, err = builder.BuildOrderSignatureV2(ethSigner, order, model.NegRiskCTFExchange)
	assert.NoError(t, err)
	assert.NotNil(t, orderSignature)

	expectedSignature = "93fac5a08e0ad400145c88084fb03c450d07faadde99b5c3a2a576489694fede3e82ff5716bbbb7a7d80c352137c5ad79da644f765beeecd6f02292dfe4675fc1c"
	assert.Equal(t, expectedSignature, common.Bytes2Hex(orderSignature))
}

func TestV2BuildSignedOrder(t *testing.T) {
	ethSigner := ethsig.NewEthPrivateKeySigner(privateKey)

	// CTFExchange - random salt
	builder := NewExchangeOrderBuilderV2Impl(chainId, nil)

	signedOrder, err := builder.BuildSignedOrderV2(ethSigner, &model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	}, model.CTFExchange)
	assert.NoError(t, err)
	assert.NotNil(t, signedOrder)

	assert.True(t, signedOrder.Salt.Int64() > 0)
	assert.Equal(t, signerAddress, signedOrder.Maker)
	assert.Equal(t, signerAddress, signedOrder.Signer)
	assert.Equal(t, "1234", signedOrder.TokenId.String())
	assert.Equal(t, "100000000", signedOrder.MakerAmount.String())
	assert.Equal(t, "50000000", signedOrder.TakerAmount.String())
	assert.Equal(t, "0", signedOrder.Side.String())
	assert.Equal(t, "0", signedOrder.SignatureType.String())
	assert.NotEmpty(t, signedOrder.Signature)
	assert.NotEmpty(t, hex.EncodeToString(signedOrder.Signature))

	// CTFExchange - specific salt
	builder = NewExchangeOrderBuilderV2Impl(chainId, func() int64 { return v2Salt })

	signedOrder, err = builder.BuildSignedOrderV2(ethSigner, &model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	}, model.CTFExchange)
	assert.NoError(t, err)
	assert.NotNil(t, signedOrder)

	assert.Equal(t, v2Salt, signedOrder.Salt.Int64())
	expectedSignature := "21b9805a44254d4f45e7803a661255546ee63c0cb10736170702aca3579a5dbc1636f43afc512a06dddc8710179b5fde2fa6d7331f27a7c42243167300f745ad1c"
	assert.Equal(t, expectedSignature, common.Bytes2Hex(signedOrder.Signature))

	// NegRiskCTFExchange - specific salt
	signedOrder, err = builder.BuildSignedOrderV2(ethSigner, &model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.BUY,
		Timestamp:   v2Timestamp,
	}, model.NegRiskCTFExchange)
	assert.NoError(t, err)
	assert.NotNil(t, signedOrder)

	expectedSignature = "93fac5a08e0ad400145c88084fb03c450d07faadde99b5c3a2a576489694fede3e82ff5716bbbb7a7d80c352137c5ad79da644f765beeecd6f02292dfe4675fc1c"
	assert.Equal(t, expectedSignature, common.Bytes2Hex(signedOrder.Signature))
}

func TestV2BuildOrderWithCustomMetadataAndBuilder(t *testing.T) {
	builder := NewExchangeOrderBuilderV2Impl(chainId, func() int64 { return v2Salt })

	metadata := "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	builderField := "0xabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcd"

	order, err := builder.BuildOrderV2(&model.OrderDataV2{
		Maker:       signerAddress.Hex(),
		TokenId:     "1234",
		MakerAmount: "100000000",
		TakerAmount: "50000000",
		Side:        model.SELL,
		Timestamp:   v2Timestamp,
		Metadata:    metadata,
		Builder:     builderField,
	})
	assert.NoError(t, err)
	assert.NotNil(t, order)

	assert.Equal(t, common.HexToHash(metadata), order.Metadata)
	assert.Equal(t, common.HexToHash(builderField), order.Builder)
	assert.Equal(t, big.NewInt(1), order.Side)
}
