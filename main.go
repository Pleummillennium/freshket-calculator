package main

import (
	"fmt"

	"freshket-calculator/calculator"
)

func main() {
	calc := calculator.NewCalculator()

	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║      Freshket Food Store Calculator      ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println()

	// Example 1: Red set + Green set (no discounts)
	example(calc,
		"Red set + Green set",
		calculator.Order{
			calculator.RedSet:   1,
			calculator.GreenSet: 1,
		},
		calculator.Options{},
	)

	// Example 2: Same order with member card
	example(calc,
		"Red set + Green set (member card)",
		calculator.Order{
			calculator.RedSet:   1,
			calculator.GreenSet: 1,
		},
		calculator.Options{HasMemberCard: true},
	)

	// Example 3: 5 Orange sets — 2 pairs discounted, 1 at full price
	example(calc,
		"5 Orange sets (2 bundle pairs)",
		calculator.Order{
			calculator.OrangeSet: 5,
		},
		calculator.Options{},
	)

	// Example 4: Mixed bundle items with member card
	example(calc,
		"4 Green + 3 Pink + 2 Orange (member card)",
		calculator.Order{
			calculator.GreenSet:  4,
			calculator.PinkSet:   3,
			calculator.OrangeSet: 2,
		},
		calculator.Options{HasMemberCard: true},
	)
}

func example(calc *calculator.Calculator, name string, order calculator.Order, opts calculator.Options) {
	total := calc.Calculate(order, opts)
	memberTag := ""
	if opts.HasMemberCard {
		memberTag = " [member -10%]"
	}
	fmt.Printf("%-44s → %7.2f THB%s\n", name, total, memberTag)
}
