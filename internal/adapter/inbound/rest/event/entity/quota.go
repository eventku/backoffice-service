package entity

type QuotaRequest struct {
	Quantity int64 `json:"quantity"`
	// Reference (tx_id) membuat operasi idempoten.
	Reference string `json:"reference"`
}
