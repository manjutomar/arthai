package api

type Trader interface {
	Submit(trading.OrderRequest) (trading.Order, error)
	Cancel(id string) (trading.Order, error)
	SetKillSwitch(on bool, reason string) error
	State() trading.State
}
