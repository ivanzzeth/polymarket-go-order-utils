package builder

import (
	"github.com/ivanzzeth/polymarket-go-order-utils/v2/pkg/model"
)

type ExchangeOrderBuilderV2 interface {
	BuildSignedOrderV2(signer Signer, orderData *model.OrderDataV2, contract model.VerifyingContract) (*model.SignedOrderV2, error)
	BuildOrderV2(orderData *model.OrderDataV2) (*model.OrderV2, error)
	BuildOrderHashV2(order *model.OrderV2, contract model.VerifyingContract) (model.OrderHash, error)
	BuildOrderSignatureV2(signer Signer, order *model.OrderV2, contract model.VerifyingContract) (model.OrderSignature, error)
}
