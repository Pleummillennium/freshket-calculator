package calculator

// Discount rates and bundle configuration.
const (
	BundleSize         = 2
	BundleDiscountRate = 0.05
	MemberDiscountRate = 0.10
)

// BundleEligibleItems are the items that qualify for the pair bundle discount.
var BundleEligibleItems = map[MenuItem]bool{
	OrangeSet: true,
	PinkSet:   true,
	GreenSet:  true,
}

// ItemDiscountRule defines a discount applied to a specific item type within an order.
// Implementations return the discount amount (not the final price).
type ItemDiscountRule interface {
	Discount(item MenuItem, qty int, unitPrice float64) float64
}

// BundleDiscount gives a percentage off for every pair of bundle-eligible items.
// For example, 5 Orange sets = 2 pairs (discounted) + 1 single (full price).
type BundleDiscount struct {
	BundleSize    int
	DiscountRate  float64
	EligibleItems map[MenuItem]bool
}

// Discount returns the total discount amount for a bundle-eligible item.
func (b *BundleDiscount) Discount(item MenuItem, qty int, unitPrice float64) float64 {
	if !b.EligibleItems[item] {
		return 0
	}
	pairs := qty / b.BundleSize
	return float64(pairs*b.BundleSize) * unitPrice * b.DiscountRate
}

// DefaultBundleDiscount returns the standard bundle discount rule as defined in the spec.
func DefaultBundleDiscount() *BundleDiscount {
	return &BundleDiscount{
		BundleSize:    BundleSize,
		DiscountRate:  BundleDiscountRate,
		EligibleItems: BundleEligibleItems,
	}
}
