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
}
