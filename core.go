package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Cut is one catalog entry of the atlas.
type Cut struct {
	Animal string
	Zone   string
	Method string // grill, roast, braise, low-slow, pan
	Rest   float64
}

var catalog = map[string]Cut{
	"ribeye":         {"beef", "rib", "grill", 10},
	"striploin":      {"beef", "loin", "grill", 10},
	"tenderloin":     {"beef", "loin", "roast", 15},
	"brisket":        {"beef", "chuck", "low-slow", 45},
	"chuck roast":    {"beef", "chuck", "braise", 20},
	"short ribs":     {"beef", "rib", "braise", 15},
	"top round":      {"beef", "round", "roast", 20},
	"pork chop":      {"pork", "loin", "pan", 5},
	"pork shoulder":  {"pork", "shoulder", "low-slow", 30},
	"pork tenderloin": {"pork", "loin", "roast", 10},
	"lamb rack":      {"lamb", "rib", "roast", 10},
	"lamb leg":       {"lamb", "round", "roast", 20},
	"chicken breast": {"poultry", "whole bird", "pan", 5},
	"whole chicken":  {"poultry", "whole bird", "roast", 15},
	"duck breast":    {"poultry", "whole bird", "pan", 8},
}

// doneness target internal temperatures (C) for red meats.
var donenessTemp = map[string]float64{
	"rare": 49, "medium-rare": 54, "medium": 60, "medium-well": 66, "well": 71,
}

// food-safety minimum internal temperature (C) per animal.
var safeMin = map[string]float64{"beef": 63, "lamb": 63, "pork": 63, "poultry": 74}

type ItemRequest struct {
	Cut         string  `json:"cut"`
	WeightG     float64 `json:"weight_g"`
	ThicknessCm float64 `json:"thickness_cm"`
	Doneness    string  `json:"doneness"`
}

type Request struct {
	Items []ItemRequest `json:"items"`
}

type Item struct {
	Cut       string  `json:"cut"`
	Animal    string  `json:"animal"`
	Zone      string  `json:"zone"`
	Method    string  `json:"method"`
	Doneness  string  `json:"doneness"`
	WeightG   float64 `json:"weight_g"`
	TargetC   float64 `json:"target_c"`
	PullC     float64 `json:"pull_c"`
	SafeMinC  float64 `json:"safe_min_c"`
	Safe      bool    `json:"safe"`
	CookMin   float64 `json:"cook_min"`
	RestMin   float64 `json:"rest_min"`
	Servings  float64 `json:"servings"`
}

type Result struct {
	Items          []Item  `json:"items"`
	TotalWeightG   float64 `json:"total_weight_g"`
	LongestCookMin float64 `json:"longest_cook_min"`
	Warnings       int     `json:"warnings"`
}

type ChartRow struct {
	Label string
	Value float64
	Color string
	Text  string
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// cookMinutes estimates cook time from method, thickness and weight.
func cookMinutes(method string, thicknessCm, weightG float64) float64 {
	switch method {
	case "grill", "pan":
		return round1(math.Pow(thicknessCm, 1.6) * 2.2)
	case "roast":
		return round1(12 + weightG*0.045)
	case "braise":
		return round1(120 + weightG*0.04)
	case "low-slow":
		return round1(weightG * 0.15) // ~75 min per 500 g at 120 C
	}
	return 0
}

func Analyze(req Request) (Result, error) {
	if len(req.Items) == 0 {
		return Result{}, fmt.Errorf("items must not be empty")
	}
	res := Result{}
	for _, it := range req.Items {
		cut, ok := catalog[strings.ToLower(strings.TrimSpace(it.Cut))]
		if !ok {
			return Result{}, fmt.Errorf("unknown cut %q (try ribeye, brisket, pork chop, lamb rack, chicken breast...)", it.Cut)
		}
		target, ok := donenessTemp[strings.ToLower(strings.TrimSpace(it.Doneness))]
		if !ok {
			return Result{}, fmt.Errorf("unknown doneness %q (rare, medium-rare, medium, medium-well, well)", it.Doneness)
		}
		if it.WeightG <= 0 || it.ThicknessCm <= 0 {
			return Result{}, fmt.Errorf("cut %s needs positive weight_g and thickness_cm", it.Cut)
		}
		if cut.Animal == "poultry" {
			target = math.Max(target, 74) // poultry is never served below 74 C in this atlas
		}
		carry := 2.0
		if it.ThicknessCm >= 4 || cut.Method == "roast" {
			carry = 4
		}
		if cut.Method == "braise" || cut.Method == "low-slow" {
			carry = 0
			target = math.Max(target, 90) // connective tissue needs ~90 C+ to melt
		}
		safe := safeMin[cut.Animal]
		item := Item{
			Cut: strings.ToLower(strings.TrimSpace(it.Cut)), Animal: cut.Animal, Zone: cut.Zone,
			Method: cut.Method, Doneness: strings.ToLower(strings.TrimSpace(it.Doneness)),
			WeightG: it.WeightG, TargetC: target, PullC: target - carry, SafeMinC: safe,
			Safe: target >= safe, CookMin: cookMinutes(cut.Method, it.ThicknessCm, it.WeightG),
			RestMin: cut.Rest, Servings: round1(it.WeightG / 180),
		}
		if !item.Safe {
			res.Warnings++
		}
		res.TotalWeightG += it.WeightG
		if item.CookMin > res.LongestCookMin {
			res.LongestCookMin = item.CookMin
		}
		res.Items = append(res.Items, item)
	}
	sort.SliceStable(res.Items, func(i, j int) bool { return res.Items[i].CookMin > res.Items[j].CookMin })
	return res, nil
}

func ChartRows(res Result) []ChartRow {
	rows := make([]ChartRow, 0, len(res.Items))
	for _, it := range res.Items {
		color := "#f59e0b"
		if !it.Safe {
			color = "#ef4444"
		}
		rows = append(rows, ChartRow{it.Cut + " (" + it.Doneness + ")", it.TargetC, color,
			fmt.Sprintf("%.0f C", it.TargetC)})
	}
	return rows
}

func DemoRequest() Request {
	return Request{Items: []ItemRequest{
		{"ribeye", 320, 3.5, "medium-rare"},
		{"brisket", 1800, 8, "well"},
		{"pork chop", 240, 2.5, "medium"},
		{"chicken breast", 200, 2.5, "well"},
		{"lamb rack", 600, 4, "medium"},
	}}
}
