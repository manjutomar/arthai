package trading

type OrderRequest struct {
	ClientID     string       `json:"clientId"`
	InstrumentID string       `json:"instrumentId"`
	Side         Side         `json:"side"`
	Type         OrderType    `json:"type"`
	Qty          int64        `json:"qty"`
	LimitPrice   domain.Price `json:"limitPrice,omitempty"`
	Product      Product      `json:"product,omitempty"`
	Source       string       `json:"source,omitempty"` // "ui" , strategy name

}
