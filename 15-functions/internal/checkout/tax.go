package checkout

type FaxFunction func(Order) Money

func NoTax(Order) Money {
	return 0
}
