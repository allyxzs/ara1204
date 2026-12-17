package main

import (
	"fmt"
	"math"
	"strings"
)

const porta = 12040

type Scenario struct {
	Price         float64 `json:"price"`
	Units         float64 `json:"units"`
	DiscountPct   float64 `json:"discountPct"`
	CommissionPct float64 `json:"commissionPct"`
	UnitCost      float64 `json:"unitCost"`
	FixedCost     float64 `json:"fixedCost"`
}

var demo = Scenario{Price: 120, Units: 800, DiscountPct: 10, CommissionPct: 8, UnitCost: 55, FixedCost: 9000}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

type Sensitivity struct {
	DiscountPct float64 `json:"discountPct"`
	Profit      float64 `json:"profit"`
	MarginPct   float64 `json:"marginPct"`
}

type Result struct {
	GrossRevenue    float64       `json:"grossRevenue"`
	NetRevenue      float64       `json:"netRevenue"`
	Commission      float64       `json:"commission"`
	VariableCost    float64       `json:"variableCost"`
	Contribution    float64       `json:"contribution"`
	Profit          float64       `json:"profit"`
	MarginPct       float64       `json:"marginPct"`
	BreakEvenUnits  float64       `json:"breakEvenUnits"`
	EffectivePrice  float64       `json:"effectivePrice"`
	Sensitivity     []Sensitivity `json:"sensitivity"`
}

func simulate(s Scenario) (Result, error) {
	if s.Price <= 0 || s.Units < 0 || s.UnitCost < 0 || s.FixedCost < 0 {
		return Result{}, fmt.Errorf("price > 0; units/costs >= 0")
	}
	if s.DiscountPct < 0 || s.DiscountPct >= 100 || s.CommissionPct < 0 || s.CommissionPct >= 100 {
		return Result{}, fmt.Errorf("discountPct/commissionPct in [0,100)")
	}
	calc := func(discount float64) (net, commission, profit, margin float64) {
		net = s.Price * (1 - discount/100) * s.Units
		commission = net * s.CommissionPct / 100
		profit = net - commission - s.UnitCost*s.Units - s.FixedCost
		if net > 0 {
			margin = 100 * profit / net
		}
		return
	}
	net, commission, profit, margin := calc(s.DiscountPct)
	eff := s.Price * (1 - s.DiscountPct/100)
	perUnit := eff*(1-s.CommissionPct/100) - s.UnitCost
	be := -1.0
	if perUnit > 0 {
		be = math.Ceil(s.FixedCost / perUnit)
	}
	var sens []Sensitivity
	for _, d := range []float64{-10, -5, 0, 5, 10} {
		nd := math.Max(0, math.Min(95, s.DiscountPct+d))
		_, _, p, m := calc(nd)
		sens = append(sens, Sensitivity{r2(nd), r2(p), r2(m)})
	}
	return Result{
		GrossRevenue: r2(s.Price * s.Units), NetRevenue: r2(net), Commission: r2(commission),
		VariableCost: r2(s.UnitCost * s.Units), Contribution: r2(net - commission - s.UnitCost*s.Units),
		Profit: r2(profit), MarginPct: r2(margin), BreakEvenUnits: be,
		EffectivePrice: r2(eff), Sensitivity: sens}, nil
}

func graficoSVG() string {
	res, _ := simulate(demo)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 820 360"><rect width="820" height="360" fill="#2b1c07"/>`)
	fmt.Fprintf(&b, `<text x="30" y="42" fill="#ffffff" font-family="sans-serif" font-size="24" font-weight="bold">ARA 1204 discount sensitivity — profit</text>`+"\n")
	max := 1.0
	for _, s := range res.Sensitivity {
		if s.Profit > max {
			max = s.Profit
		}
	}
	for i, s := range res.Sensitivity {
		y := 70 + i*54
		w := int(460 * math.Max(0, s.Profit) / max)
		fmt.Fprintf(&b, `<text x="30" y="%d" fill="#ffe9c4" font-family="sans-serif" font-size="18">discount %.0f%%</text><rect x="200" y="%d" width="%d" height="32" rx="16" fill="#ffb02e"/><text x="%d" y="%d" fill="#ffb02e" font-family="sans-serif" font-size="18">%.0f</text>`+"\n",
			y+23, s.DiscountPct, y, w, 215+w, y+23, s.Profit)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
