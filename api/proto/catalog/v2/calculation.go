package catalogv2

// At resolves the threshold applicable to the specified level on this axis.
func (p *Progression) At(level int32) (*Value, bool) {
	var best *Threshold
	for _, threshold := range p.GetThresholds() {
		if threshold.GetLevel() > level || p.GetExact() && threshold.GetLevel() != level {
			continue
		}
		if best == nil || threshold.GetLevel() > best.GetLevel() {
			best = threshold
		}
	}
	if best == nil || best.GetValue() == nil {
		return nil, false
	}
	return best.Value, true
}

// Average evaluates the expected roll using a supplied modifier when required.
func (d *Dice) Average(stats map[string]float64) (float64, bool) {
	if d == nil {
		return 0, false
	}
	total := float64(d.Bonus)
	for _, term := range d.Terms {
		if term.Count < 0 || term.Sides < 1 {
			return 0, false
		}
		total += float64(term.Count) * (1 + float64(term.Sides)) / 2
	}
	if d.StatisticBonus != "" {
		n, ok := stats[d.StatisticBonus]
		if !ok {
			return 0, false
		}
		total += n
	}
	return total, true
}

// Number evaluates a scalar or the average of a roll using explicit axes and statistics.
func (v *Value) Number(axes map[string]int32, stats map[string]float64) (float64, bool) {
	switch x := v.GetValue().(type) {
	case *Value_Fixed:
		return float64(x.Fixed), true
	case *Value_Dice:
		return x.Dice.Average(stats)
	case *Value_Statistic:
		n, ok := stats[x.Statistic]
		return n, ok
	case *Value_Progression:
		level, ok := axes[x.Progression.GetAxis()]
		if !ok {
			return 0, false
		}
		selected, ok := x.Progression.At(level)
		if !ok {
			return 0, false
		}
		return selected.Number(axes, stats)
	case *Value_Measure:
		return x.Measure.GetQuantity(), x.Measure != nil
	default:
		return 0, false
	}
}

// CostForSlot returns the explicitly published charge cost for a slot level.
func (c *Cast) CostForSlot(level int32) (int32, bool) {
	for _, slot := range c.GetSlotByCost() {
		if slot.GetLevel() == level {
			return slot.GetCost(), true
		}
	}
	return 0, false
}

// Length converts a verified length into the requested unit.
func (m *Measure) Length(unit string) (float64, bool) {
	if m.GetDimension() != "length" {
		return 0, false
	}
	meters := map[string]float64{"ft": 0.3048, "mi": 1609.344, "m": 1, "km": 1000}
	from, ok := meters[m.Unit]
	if !ok {
		return 0, false
	}
	to, ok := meters[unit]
	if !ok {
		return 0, false
	}
	return m.Quantity * from / to, true
}

// ApplyNumeric returns the result of a scalar modifier whose requirements have been met.
// For alternate_ac_dex, supply the Dexterity modifier in the statistics map.
func (m *Modifier) ApplyNumeric(base float64, axes map[string]int32, stats map[string]float64) (float64, bool) {
	n, ok := m.GetValue().Number(axes, stats)
	if !ok {
		return base, false
	}
	switch m.GetOperation() {
	case "add":
		return base + n, true
	case "minimum":
		return max(base, n), true
	case "replace":
		return n, true
	case "multiply":
		return base * n, true
	case "alternate_ac_dex":
		dex, ok := stats["dexterity_modifier"]
		if !ok {
			return base, false
		}
		return n + dex, true
	default:
		return base, false
	}
}
