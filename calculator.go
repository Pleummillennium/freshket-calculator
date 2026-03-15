package calculator

import "math"

// Order maps a MenuItem to the quantity ordered by the customer.
type Order map[MenuItem]int

// Options holds per-calculation settings such as membership status.
type Options struct {
	HasMemberCard bool
}

// Calculator computes the total price of an order, applying all configured discount rules.
type Calculator struct {
	itemDiscounts []ItemDiscountRule
}

// NewCalculator returns a Calculator pre-loaded with the standard discount rules.
func NewCalculator() *Calculator {
	return &Calculator{
		itemDiscounts: []ItemDiscountRule{
			DefaultBundleDiscount(),
		},
	}
}

// Calculate returns the total price for the given order, rounded to 2 decimal places.
// Item-level discounts (e.g. bundle pairs) are applied first, then order-level discounts
// (e.g. member card) are applied to the subtotal.
func (c *Calculator) Calculate(order Order, opts Options) float64 {
	subtotal := c.calculateSubtotal(order)
	total := c.applyTotalDiscounts(subtotal, opts)
	return math.Round(total*100) / 100
}

// calculateSubtotal sums each item's total after applying all item-level discount rules.
func (c *Calculator) calculateSubtotal(order Order) float64 {
	subtotal := 0.0
	for item, qty := range order {
		price, ok := MenuPrices[item]
		if !ok || qty <= 0 {
			continue
		}
		subtotal += c.calculateItemTotal(item, qty, price)
	}
	return subtotal
}

// calculateItemTotal computes the net price for one item type after item discounts.
func (c *Calculator) calculateItemTotal(item MenuItem, qty int, unitPrice float64) float64 {
	total := float64(qty) * unitPrice
	for _, rule := range c.itemDiscounts {
		total -= rule.Discount(item, qty, unitPrice)
	}
	return total
}

// applyTotalDiscounts applies order-level discounts to the subtotal.
func (c *Calculator) applyTotalDiscounts(subtotal float64, opts Options) float64 {
	if opts.HasMemberCard {
		subtotal *= (1 - MemberDiscountRate)
	}
	return subtotal
}
