package types

type Cotacao struct {
	Bid string `json:"bid"`
}

type CotacaoResponse struct {
	USDBRL Cotacao `json:"USDBRL"`
}
type ErrorResponse struct {
	Message string `json:"message"`
}
