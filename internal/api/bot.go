package api

type BotControl interface {
	BotStatus() strategy.BotStatus
}
