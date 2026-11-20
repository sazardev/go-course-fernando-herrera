package checkout

import (
	"errors"
	"strconv"
	"strings"
)

func TryChangeCustomerByValue(o Order, name string) {
	o.Customer = name
}

func ChangeCustomerByPointer(o *Order, name string) {
	o.Customer = name
}

func setCity(o Order, city string) {
	if o.Meta == nil {
		o.Meta = map[string]string{}
	}

	o.Meta["city"] = city
}

func ValdiateOrder(order Order) error {
	if order.ID == "" {
		return errors.New("ID is required")
	}

	if order.Customer == "" {
		return errors.New("customer is required")
	}

	if order.Items == nil {
		return errors.New("items is required")
	}

	if len(order.Items) == 0 {
		return errors.New("items must have at least one item")
	}

	for index, item := range order.Items {
		if item.SKU == "" {
			return errors.New("item " + strconv.Itoa(index) + " SKU is required")
		}

		if item.Name == "" {
			return errors.New("item " + strconv.Itoa(index) + " name is required")
		}

		if item.Price <= 0 {
			return errors.New("item " + strconv.Itoa(index) + " price must be greater than zero")
		}

		if item.Quantity <= 0 {
			return errors.New("item " + strconv.Itoa(index) + " quantity must be greater than zero")
		}
	}

	return nil
}

func ValidateCoupon(code string) (Coupon, error) {
	coupon := strings.TrimSpace(strings.ToUpper(code))

	if coupon == "" {
		return Coupon{}, errors.New("coupon code is required")
	}

	switch coupon {
	case "SAVE10":
		return Coupon{
			Code: code,
			Kind: "PERCENT",
			Val:  10,
		}, nil
	case "SAVE20":
		return Coupon{
			Code: code,
			Kind: "PERCENT",
			Val:  20,
		}, nil
	case "SAVE30":
		return Coupon{
			Code: code,
			Kind: "PERCENT",
			Val:  30,
		}, nil
	default:
		return Coupon{}, errors.New("coupon code is invalid")
	}
}
