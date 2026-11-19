package checkout

type Money = int

type Item struct {
	SKU      string
	Name     string
	Price    Money
	Quantity int
}

type Order struct {
	ID       string
	Customer string
	Items    []Item
	Meta     map[string]string
}
