package calculator_test

import (
	"testing"

	"freshket-calculator/calculator"
)

func newCalc() *calculator.Calculator {
	return calculator.NewCalculator()
}

// --- Spec examples ---

func TestSpecExample_RedAndGreenSet(t *testing.T) {
	// Spec: Red set + Green set = 90 THB
	calc := newCalc()
	order := calculator.Order{
		calculator.RedSet:   1,
		calculator.GreenSet: 1,
	}
	assertPrice(t, calc, order, calculator.Options{}, 90)
}

func TestSpecExample_RedAndGreenSet_WithMemberCard(t *testing.T) {
	// Spec: Red set + Green set with member card = 81 THB (10% off 90)
	calc := newCalc()
	order := calculator.Order{
		calculator.RedSet:   1,
		calculator.GreenSet: 1,
	}
	assertPrice(t, calc, order, calculator.Options{HasMemberCard: true}, 81)
}

func TestSpecExample_FiveOrangeSets(t *testing.T) {
	// Spec: 5 Orange sets → 2 pairs discounted + 1 single
	// 4 * 120 * 0.95 + 1 * 120 = 456 + 120 = 576 THB
	calc := newCalc()
	order := calculator.Order{calculator.OrangeSet: 5}
	assertPrice(t, calc, order, calculator.Options{}, 576)
}

// --- Bundle discount ---

func TestBundleDiscount_TwoOrangeSets(t *testing.T) {
	// 1 pair: 2 * 120 * 0.95 = 228 THB
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{calculator.OrangeSet: 2}, calculator.Options{}, 228)
}

func TestBundleDiscount_TwoPinkSets(t *testing.T) {
	// 1 pair: 2 * 80 * 0.95 = 152 THB
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{calculator.PinkSet: 2}, calculator.Options{}, 152)
}

func TestBundleDiscount_TwoGreenSets(t *testing.T) {
	// 1 pair: 2 * 40 * 0.95 = 76 THB
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{calculator.GreenSet: 2}, calculator.Options{}, 76)
}

func TestBundleDiscount_OddQuantity(t *testing.T) {
	// 3 Pink sets: 1 pair (discounted) + 1 single
	// 2 * 80 * 0.95 + 1 * 80 = 152 + 80 = 232 THB
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{calculator.PinkSet: 3}, calculator.Options{}, 232)
}

func TestBundleDiscount_FourGreenSets(t *testing.T) {
	// 2 pairs: 4 * 40 * 0.95 = 152 THB
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{calculator.GreenSet: 4}, calculator.Options{}, 152)
}

func TestNoBundleDiscount_SingleEligibleItem(t *testing.T) {
	// 1 Orange set — no pair, full price
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{calculator.OrangeSet: 1}, calculator.Options{}, 120)
}

func TestNoBundleDiscount_NonEligibleItems(t *testing.T) {
	// Red, Blue, Yellow, Purple are not bundle-eligible
	calc := newCalc()
	order := calculator.Order{
		calculator.RedSet:    2,
		calculator.BlueSet:   2,
		calculator.YellowSet: 2,
		calculator.PurpleSet: 2,
	}
	// 2*50 + 2*30 + 2*50 + 2*90 = 440 THB
	assertPrice(t, calc, order, calculator.Options{}, 440)
}

// --- Member card discount ---

func TestMemberCardOnly_NoBundle(t *testing.T) {
	// 2 Red sets (not bundle eligible): 100 * 0.9 = 90 THB
	calc := newCalc()
	order := calculator.Order{calculator.RedSet: 2}
	assertPrice(t, calc, order, calculator.Options{HasMemberCard: true}, 90)
}

func TestMemberCardWithBundleDiscount(t *testing.T) {
	// 2 Orange sets: bundle = 228, then member card: 228 * 0.9 = 205.2 THB
	calc := newCalc()
	order := calculator.Order{calculator.OrangeSet: 2}
	assertPrice(t, calc, order, calculator.Options{HasMemberCard: true}, 205.2)
}

// --- Combined scenarios ---

func TestMixedBundleItems(t *testing.T) {
	// 4 Green (2 pairs): 4*40*0.95 = 152
	// 3 Pink (1 pair + 1): 2*80*0.95 + 1*80 = 232
	// 2 Orange (1 pair): 2*120*0.95 = 228
	// Total: 152 + 232 + 228 = 612 THB
	calc := newCalc()
	order := calculator.Order{
		calculator.GreenSet:  4,
		calculator.PinkSet:   3,
		calculator.OrangeSet: 2,
	}
	assertPrice(t, calc, order, calculator.Options{}, 612)
}

func TestMixedBundleItems_WithMemberCard(t *testing.T) {
	// Same as above, then member card: 612 * 0.9 = 550.8 THB
	calc := newCalc()
	order := calculator.Order{
		calculator.GreenSet:  4,
		calculator.PinkSet:   3,
		calculator.OrangeSet: 2,
	}
	assertPrice(t, calc, order, calculator.Options{HasMemberCard: true}, 550.8)
}

func TestAllItemsOneEach(t *testing.T) {
	// 50+40+30+50+80+90+120 = 460 THB (all qty=1, no bundle triggers)
	calc := newCalc()
	order := calculator.Order{
		calculator.RedSet:    1,
		calculator.GreenSet:  1,
		calculator.BlueSet:   1,
		calculator.YellowSet: 1,
		calculator.PinkSet:   1,
		calculator.PurpleSet: 1,
		calculator.OrangeSet: 1,
	}
	assertPrice(t, calc, order, calculator.Options{}, 460)
}

// --- Edge cases ---

func TestEmptyOrder(t *testing.T) {
	calc := newCalc()
	assertPrice(t, calc, calculator.Order{}, calculator.Options{}, 0)
}

func TestZeroQuantityIsIgnored(t *testing.T) {
	// Blue set qty=0 should not affect the total
	calc := newCalc()
	order := calculator.Order{
		calculator.RedSet:  1,
		calculator.BlueSet: 0,
	}
	assertPrice(t, calc, order, calculator.Options{}, 50)
}

// --- Helper ---

func assertPrice(t *testing.T, calc *calculator.Calculator, order calculator.Order, opts calculator.Options, want float64) {
	t.Helper()
	got := calc.Calculate(order, opts)
	if got != want {
		t.Errorf("Calculate() = %.2f THB, want %.2f THB", got, want)
	}
}
