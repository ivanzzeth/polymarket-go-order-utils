package model

type SignatureTypeV2 = int

const (
	SignatureTypeV2EOA            SignatureTypeV2 = 0
	SignatureTypeV2PolyProxy      SignatureTypeV2 = 1
	SignatureTypeV2PolyGnosisSafe SignatureTypeV2 = 2
	SignatureTypeV2Poly1271       SignatureTypeV2 = 3
)
