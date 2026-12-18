
package main

import (
	"fmt"
	"math"
	"sort"
)

// ARA 1516 Credit Score Explainer — illustrative 300-1000 model, stdlib only.

type Profile struct {
	PaymentHistoryPct float64 `json:"payment_history_pct"`
	UtilizationPct    float64 `json:"utilization_pct"`
	CreditAgeYears    float64 `json:"credit_age_years"`
	AccountMix        float64 `json:"account_mix"`
	Inquiries12m      float64 `json:"inquiries_12m"`
}

type Factor struct {
	Name       string  `json:"name"`
	Points     float64 `json:"points"`
	MaxPoints  float64 `json:"max_points"`
	SharePct   float64 `json:"share_pct"`
	Assessment string  `json:"assessment"`
}

type Improvement struct {
	Action       string  `json:"action"`
	PotentialGain int    `json:"potential_gain"`
	NewScore     int     `json:"new_score"`
}

type Stat struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type Row struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Value  string `json:"value"`
}
type ChartItem struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type Result struct {
	Agent         string        `json:"agent"`
	ReferenceDate string        `json:"reference_date"`
	Headline      string        `json:"headline"`
	Score         int           `json:"score"`
	Band          string        `json:"band"`
	Stats         []Stat        `json:"stats"`
	Rows          []Row         `json:"rows"`
	Factors       []Factor      `json:"factors"`
	Plan          []Improvement `json:"improvement_plan"`
	Chart         []ChartItem   `json:"chart"`
	Disclaimer    string        `json:"disclaimer"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func factorPoints(p Profile) []Factor {
	raw := []struct {
		name string
		pts  float64
		max  float64
	}{
		{"payment_history", 350 * clamp(p.PaymentHistoryPct, 0, 100) / 100, 350},
		{"utilization", 300 * clamp(1-p.UtilizationPct/100, 0, 1), 300},
		{"credit_age", 150 * clamp(p.CreditAgeYears/10, 0, 1), 150},
		{"account_mix", 100 * clamp(p.AccountMix, 0, 5) / 5, 100},
		{"inquiries", 100 * clamp(1-p.Inquiries12m/6, 0, 1), 100},
	}
	out := make([]Factor, 0, len(raw))
	for _, r := range raw {
		share := r.pts / r.max * 100
		assessment := "weak"
		if share >= 80 {
			assessment = "strong"
		} else if share >= 55 {
			assessment = "ok"
		}
		out = append(out, Factor{Name: r.name, Points: round2(r.pts), MaxPoints: r.max, SharePct: round2(share), Assessment: assessment})
	}
	return out
}

func scoreOf(p Profile) int {
	total := 0.0
	for _, f := range factorPoints(p) {
		total += f.Points
	}
	return int(clamp(math.Round(total), 300, 1000))
}

func bandOf(score int) string {
	switch {
	case score >= 800:
		return "excellent"
	case score >= 650:
		return "good"
	case score >= 500:
		return "fair"
	default:
		return "poor"
	}
}

func Analyze(p Profile) (Result, error) {
	if p.PaymentHistoryPct < 0 || p.PaymentHistoryPct > 100 {
		return Result{}, fmt.Errorf("payment_history_pct must be 0-100")
	}
	if p.UtilizationPct < 0 || p.UtilizationPct > 100 {
		return Result{}, fmt.Errorf("utilization_pct must be 0-100")
	}
	if p.CreditAgeYears < 0 || p.CreditAgeYears > 80 {
		return Result{}, fmt.Errorf("credit_age_years must be 0-80")
	}
	if p.AccountMix < 0 || p.AccountMix > 5 {
		return Result{}, fmt.Errorf("account_mix must be 0-5")
	}
	if p.Inquiries12m < 0 || p.Inquiries12m > 50 {
		return Result{}, fmt.Errorf("inquiries_12m must be 0-50")
	}
	score := scoreOf(p)
	factors := factorPoints(p)

	scenarios := []struct {
		action string
		mutate func(Profile) Profile
	}{
		{"pay_on_time_12m", func(q Profile) Profile { q.PaymentHistoryPct = clamp(q.PaymentHistoryPct+8, 0, 100); return q }},
		{"utilization_to_30pct", func(q Profile) Profile { q.UtilizationPct = math.Min(q.UtilizationPct, 30); return q }},
		{"utilization_to_10pct", func(q Profile) Profile { q.UtilizationPct = math.Min(q.UtilizationPct, 10); return q }},
		{"no_new_inquiries_12m", func(q Profile) Profile { q.Inquiries12m = 0; return q }},
		{"one_more_year_of_history", func(q Profile) Profile { q.CreditAgeYears++; return q }},
		{"add_one_account_type", func(q Profile) Profile { q.AccountMix = clamp(q.AccountMix+1, 0, 5); return q }},
	}
	plan := []Improvement{}
	for _, sc := range scenarios {
		ns := scoreOf(sc.mutate(p))
		if ns > score {
			plan = append(plan, Improvement{Action: sc.action, PotentialGain: ns - score, NewScore: ns})
		}
	}
	sort.Slice(plan, func(i, j int) bool { return plan[i].PotentialGain > plan[j].PotentialGain })
	topGain := 0
	if len(plan) > 0 {
		topGain = plan[0].PotentialGain
	}

	rows := []Row{}
	chart := []ChartItem{}
	for _, f := range factors {
		rows = append(rows, Row{Title: f.Name,
			Detail: fmt.Sprintf("%.0f of %.0f points · %s", f.Points, f.MaxPoints, f.Assessment),
			Value:  fmt.Sprintf("%.1f%%", f.SharePct)})
		chart = append(chart, ChartItem{Label: f.Name, Value: f.Points})
	}
	return Result{
		Agent: "ara1516", ReferenceDate: "2026-12-18",
		Headline: fmt.Sprintf("%d", score), Score: score, Band: bandOf(score),
		Stats: []Stat{
			{Key: "stat1", Value: fmt.Sprintf("%d", score)},
			{Key: "stat2", Value: bandOf(score)},
			{Key: "stat3", Value: fmt.Sprintf("%.0f%%", p.UtilizationPct)},
			{Key: "stat4", Value: fmt.Sprintf("+%d", topGain)},
		},
		Rows: rows, Factors: factors, Plan: plan, Chart: chart,
		Disclaimer: "Educational explainer only — not your real credit score, not a credit bureau, not financial or legal advice.",
	}, nil
}

func DemoProfile() Profile {
	return Profile{PaymentHistoryPct: 92, UtilizationPct: 46, CreditAgeYears: 6, AccountMix: 3, Inquiries12m: 2}
}
func Demo() Result {
	r, _ := Analyze(DemoProfile())
	return r
}
