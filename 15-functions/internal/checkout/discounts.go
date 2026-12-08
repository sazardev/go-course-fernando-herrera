package checkout

type DiscountFunction func(Order) Money

type Coupon struct {
	Code string
	Kind string
	Val  int
}

func ApplyCouponCodes(order *Order, codes ...string) {
	if order.Meta == nil {
		order.Meta = map[string]string{}
	}

	order.Meta["coupons"] = joinCoupons(codes)
}

func joinCoupons(coupons []string) string {
	if len(coupons) == 0 {
		return ""
	}

	out := coupons[0]
	for i := 1; i < len(coupons); i++ {
		out += "," + coupons[i]
	}

	return out
}

func FindItem(order Order, sku string) (Item, bool) {
	for _, item := range order.Items {
		if item.SKU == sku {
			return item, true
		}
	}

	return Item{}, false
}

func GetMeta(order Order, key string) (string, bool) {
	if order.Meta == nil {
		return "", false
	}

	value, ok := order.Meta[key]

	return value, ok
}

func FlatDiscount(amount Money) DiscountFunction {
	return func(o Order) Money {
		return amount
	}
}

func ThresholdPercentDiscount(min Money, percent int) DiscountFunction {
	return func(o Order) Money {
		sub := CalcSubtotal(o)
		if sub < min {
			return 0
		}

		return sub * Money(percent) / 100
	}
}

func MakeSKUDiscount(sku string, discount Money) DiscountFunction {
	return func(o Order) Money {
		_, ok := FindItem(o, sku)

		if !ok {
			return 0
		}

		return discount
	}
}
