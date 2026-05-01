package utils

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ivanzzeth/polymarket-go-order-utils/v2/pkg/config"
	"github.com/ivanzzeth/polymarket-go-order-utils/v2/pkg/model"
)

func GetVerifyingContractAddress(chainId *big.Int, contract model.VerifyingContract) (common.Address, error) {
	contracts, err := config.GetContracts(chainId.Int64())
	if err != nil {
		return common.Address{}, err
	}

	switch contract {
	case model.CTFExchange:
		return contracts.Exchange, nil
	case model.NegRiskCTFExchange:
		return contracts.NegRiskExchange, nil
	case model.CTFExchangeV2:
		return contracts.ExchangeV2, nil
	case model.NegRiskCTFExchangeV2:
		return contracts.NegRiskExchangeV2, nil
	}

	return common.Address{}, fmt.Errorf("invalid contract")
}
