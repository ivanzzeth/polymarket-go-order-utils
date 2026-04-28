package model

type VerifyingContract = int

const (
	CTFExchange VerifyingContract = iota
	NegRiskCTFExchange
	// V2 contracts
	CTFExchangeV2
	NegRiskCTFExchangeV2
)
