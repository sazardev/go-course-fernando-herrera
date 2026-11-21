package checkout

func NewOrder(id, customer string) Order {
	return Order{
		ID:       id,
		Customer: customer,
		Items:    []Item{},
		Meta:     map[string]string{},
	}
}

func AddItem(o *Order, item Item) {
	o.Items = append(o.Items, item)
}

func RemoveItem(o *Order, sku string) bool {
	for i, item := range o.Items {
		if item.SKU == sku {
			o.Items = append(o.Items[:i], o.Items[i+1:]...)
			return true
		}
	}

	return false
}

func CalcLineTotal(item Item) Money {
	return item.Price * Money(item.Quantity)
}

func CalcSubtotal(order Order) Money {
	var subtotal Money

	for _, item := range order.Items {
		subtotal += CalcLineTotal(item)
	}

	return subtotal
}

func CalcTotalQuantity(order Order) int {
	totalQuantity := 0

	for _, item := range order.Items {
		totalQuantity += item.Quantity
	}

	return totalQuantity
}

func AddItems(o *Order, items ...Item) {
	o.Items = append(o.Items, items...)
}

func IndexOfItem(order Order, sku string) (int, bool) {
	for index, item := range order.Items {
		if item.SKU == sku {
			return index, true
		}
	}

	return -1, false
}

func Compute(order Order) (t Totals, err error) {
	defer Track("Compute")()

	if err = ValdiateOrder(order); err != nil {
		return Totals{}, err
	}

	t.Subtotal = CalcSubtotal(order)
	t.Total = t.Subtotal - t.Discount + t.Tax + t.Shipping

	return
}
