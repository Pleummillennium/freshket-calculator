# Freshket Food Store Calculator

A Go implementation of a food store calculator with bundle and membership discounts.

## Menu

| Item       | Price (THB) |
|------------|-------------|
| Red set    | 50          |
| Green set  | 40          |
| Blue set   | 30          |
| Yellow set | 50          |
| Pink set   | 80          |
| Purple set | 90          |
| Orange set | 120         |

## Discount Rules

| Rule                | Condition                                      | Discount         |
|---------------------|------------------------------------------------|------------------|
| Bundle discount     | Every 2 of Orange, Pink, or Green sets ordered | 5% off per pair  |
| Member card         | Customer presents a member card                | 10% off total    |

**Order of application:** bundle discounts are applied per item first, then the member card discount is applied to the subtotal.

## Project Structure

```
freshket-calculator/
├── main.go                       # Demo entry point
├── go.mod
├── Makefile
└── calculator/
    ├── menu.go                   # Menu items and prices
    ├── discount.go               # Discount interfaces and rules
    ├── calculator.go             # Calculator logic
    └── calculator_test.go        # Unit tests
```

## Getting Started

**Requirements:** Go 1.21+

```bash
# Run the demo
make run

# Run all tests
make test

# Run tests with verbose output
make test-verbose
```

## Examples

```
Red set + Green set                          →   90.00 THB
Red set + Green set (member card)            →   81.00 THB [member -10%]
5 Orange sets (2 bundle pairs)               →  576.00 THB
4 Green + 3 Pink + 2 Orange (member card)    →  550.80 THB [member -10%]
```

## Design Decisions

**Extensibility** — Adding a new menu item requires only one line in `MenuPrices` (and optionally `BundleEligibleItems`). New item-level discount rules can be added by implementing the `ItemDiscountRule` interface and passing them to `NewCalculator`.

**Separation of concerns** — Menu data (`menu.go`), discount rules (`discount.go`), and calculation logic (`calculator.go`) are each in their own file, making them easy to modify independently.

**Rounding** — The final total is rounded to 2 decimal places to avoid floating-point drift in displayed prices.
