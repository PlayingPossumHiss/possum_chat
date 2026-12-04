package entity

type AuctionVariant struct {
	Name string
	// Сумма в копейках
	Sum int64
	// Выбыл
	IsOut bool
}
