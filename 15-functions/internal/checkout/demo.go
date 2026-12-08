package checkout

import (
	"fmt"
	"strconv"
)

func RunDemo() {
	PrintHeader("Hola Checkout Engine")

	order := NewOrder("123", "John Doe")
	AddItem(&order, Item{SKU: "12345", Name: "pollo", Price: 10, Quantity: 2})
	AddItem(&order, Item{SKU: "67890", Name: "papas", Price: 5, Quantity: 1})
	AddItem(&order, Item{SKU: "12345", Name: "pollo", Price: 10, Quantity: 8})

	PrintKV("Order ID", order.ID)
	PrintKV("Customer", order.Customer)
	PrintKV("Items", strconv.Itoa(len(order.Items)))

	remove := RemoveItem(&order, "12345")
	PrintKV("Remove Item", strconv.FormatBool(remove))

	subtotal := CalcSubtotal(order)
	quantity := CalcTotalQuantity(order)

	fmt.Printf("Subtotal: %d\n", subtotal)
	fmt.Printf("Quantity: %d\n", quantity)

	PrintDivier()

	TryChangeCustomerByValue(order, "jane dow")
	PrintKV("Customer", order.Customer)

	ChangeCustomerByPointer(&order, "jane dow")
	PrintKV("Customer", order.Customer)

	setCity(order, "New York")
	PrintKV("City", order.Meta["city"])

	items := []Item{
		{SKU: "02931", Name: "Hamburguer", Price: 10, Quantity: 1},
		{SKU: "02932", Name: "Pizza", Price: 10, Quantity: 1},
		{SKU: "02933", Name: "Hotdog", Price: 10, Quantity: 1},
		{SKU: "02934", Name: "Soda", Price: 10, Quantity: 1},
		{SKU: "02935", Name: "Coca Cola", Price: 0, Quantity: 1},
	}

	AddItems(&order, items...)
	PrintKV("Items", strconv.Itoa(len(order.Items)))

	for _, item := range order.Items {
		PrintKV("Item", item.Name)
	}

	findItem, ok := FindItem(order, "02931")

	if ok {
		PrintKV("Item found!: ", findItem.Name)
	} else {
		PrintKV("Item", "Not Found")
	}

	getMeta, extraGetMeta := GetMeta(order, "city")
	PrintKV("Get Meta", getMeta)
	PrintKV("Extra Get Meta", strconv.FormatBool(extraGetMeta))

	indexOfItem, found := IndexOfItem(order, "02931")
	PrintKV("Index of Item", strconv.Itoa(indexOfItem))
	PrintKV("Found", strconv.FormatBool(found))

	err := ValdiateOrder(order)
	if err != nil {
		fmt.Println("Error: ", err)
	}

	couponValue, couponError := ValidateCoupon("SAVE10")
	couponUnvalue, couponUnError := ValidateCoupon("SAVE100")

	if couponError != nil {
		fmt.Println("Error: ", couponError)
	} else {
		fmt.Println("Coupon Value: ", couponValue)
	}

	if couponUnError != nil {
		fmt.Println("Error: ", couponUnError)
	} else {
		fmt.Println("Coupon Unvalue: ", couponUnvalue)
	}

	PrintDivier()

	computeValue, computeError := Compute(order)
	if computeError != nil {
		fmt.Println("Error: ", computeError)
	} else {
		fmt.Println("Compute Value: ", computeValue)
	}

	PrintDivier()

	PrintKV("Descuento: ", strconv.Itoa(FlatDiscount(200)(order)))
	th := ThresholdPercentDiscount(200, 10)
	PrintKV("Descuento: ", strconv.Itoa(th(order)))

	PrintDivier()

	cityDiscount := func(order Order) Money {
		city, _ := GetMeta(order, "city")

		if city == "New York" {
			return 200
		}

		return 0
	}

	PrintKV("Descuento en la funcion anonima: ", strconv.Itoa(cityDiscount(order)))

	PrintDivier()

	discountKeyboaurd := MakeSKUDiscount("TECH", 500)

	fmt.Println("Descuento en closure: ", discountKeyboaurd(order))
}
