package model

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type OrderDataV2 struct {
	Maker         string
	TokenId       string
	MakerAmount   string
	TakerAmount   string
	Side          Side
	Signer        string
	SignatureType SignatureTypeV2
	Timestamp     string
	Metadata      string
	Builder       string
	Expiration    string
}

type OrderV2 struct {
	Salt          *big.Int
	Maker         common.Address
	Signer        common.Address
	TokenId       *big.Int
	MakerAmount   *big.Int
	TakerAmount   *big.Int
	Side          *big.Int
	SignatureType *big.Int
	Timestamp     *big.Int
	Metadata      common.Hash
	Builder       common.Hash
	Expiration    *big.Int
}

type SignedOrderV2 struct {
	OrderV2
	Signature OrderSignature
	OrderHash OrderHash
}
