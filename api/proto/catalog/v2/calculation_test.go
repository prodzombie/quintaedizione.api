package catalogv2

import "testing"

func TestProgressionAndDice(t *testing.T) {
	p := &Progression{Axis: "class_level", Thresholds: []*Threshold{
		{Level: 1, Value: &Value{Value: &Value_Fixed{Fixed: 0}}},
		{Level: 5, Value: &Value{Value: &Value_Dice{Dice: &Dice{Terms: []*DiceTerm{{Count: 2, Sides: 6}}, Bonus: 3, StatisticBonus: "casting_ability_modifier"}}}},
	}}
	v, ok := p.At(6)
	if !ok {
		t.Fatal("missing threshold")
	}
	if n, ok := v.Number(nil, map[string]float64{"casting_ability_modifier": 2}); !ok || n != 12 {
		t.Fatalf("average = %v, %v", n, ok)
	}
	p.Exact = true
	if _, ok := p.At(6); ok {
		t.Fatal("exact threshold wrongly extrapolated")
	}
}
func TestChargeCost(t *testing.T) {
	c := &Cast{Resource: "charges", SlotByCost: []*SlotCost{{Cost: 1, Level: 3}, {Cost: 2, Level: 4}}}
	if cost, ok := c.CostForSlot(4); !ok || cost != 2 {
		t.Fatalf("cost = %d, %v", cost, ok)
	}
	if _, ok := c.CostForSlot(5); ok {
		t.Fatal("invalid slot accepted")
	}
}
