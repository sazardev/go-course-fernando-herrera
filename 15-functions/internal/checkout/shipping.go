package checkout

type ShippingFunction func(Order) Money

func FreeShipping(Order) Money {
	return 0
}
