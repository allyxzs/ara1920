package main

import (
	"math"
	"testing"
)

func TestDemoAtlas(t *testing.T) {
	res, err := Analyze(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 5 || res.TotalWeightG != 3160 {
		t.Fatalf("items=%d weight=%v", len(res.Items), res.TotalWeightG)
	}
	// sorted by cook time: brisket low-slow first (1800 g * 0.15 = 270 min)
	if res.Items[0].Cut != "brisket" || res.Items[0].CookMin != 270 || res.LongestCookMin != 270 {
		t.Fatalf("first = %+v", res.Items[0])
	}
	byCut := map[string]Item{}
	for _, it := range res.Items {
		byCut[it.Cut] = it
	}
	if byCut["ribeye"].TargetC != 54 || byCut["ribeye"].PullC != 52 || byCut["ribeye"].Zone != "rib" {
		t.Fatalf("ribeye = %+v", byCut["ribeye"])
	}
	if byCut["chicken breast"].TargetC != 74 || !byCut["chicken breast"].Safe {
		t.Fatalf("chicken = %+v", byCut["chicken breast"])
	}
	// pork chop medium (60 C), lamb medium (60 C) and ribeye medium-rare
	// (54 C) are all below the 63 C safety minimum -> 3 warnings
	if res.Warnings != 3 || byCut["pork chop"].Safe {
		t.Fatalf("warnings=%d pork=%+v", res.Warnings, byCut["pork chop"])
	}
	if math.Abs(byCut["lamb rack"].Servings-3.3) > 0.01 {
		t.Fatalf("servings = %v", byCut["lamb rack"].Servings)
	}
}

func TestPoultryNeverBelow74(t *testing.T) {
	res, err := Analyze(Request{Items: []ItemRequest{{"chicken breast", 200, 2.5, "rare"}}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Items[0].TargetC != 74 || !res.Items[0].Safe {
		t.Fatalf("poultry rare must be raised to 74: %+v", res.Items[0])
	}
}

func TestBraiseTargetForCollagen(t *testing.T) {
	res, _ := Analyze(Request{Items: []ItemRequest{{"chuck roast", 1200, 9, "medium"}}})
	if res.Items[0].TargetC != 90 || res.Items[0].Method != "braise" {
		t.Fatalf("braise = %+v", res.Items[0])
	}
}

func TestErrors(t *testing.T) {
	if _, err := Analyze(Request{}); err == nil {
		t.Fatal("empty items should fail")
	}
	if _, err := Analyze(Request{Items: []ItemRequest{{"unicorn", 100, 2, "rare"}}}); err == nil {
		t.Fatal("unknown cut should fail")
	}
	if _, err := Analyze(Request{Items: []ItemRequest{{"ribeye", 100, 2, "blue"}}}); err == nil {
		t.Fatal("unknown doneness should fail")
	}
	if _, err := Analyze(Request{Items: []ItemRequest{{"ribeye", 0, 2, "rare"}}}); err == nil {
		t.Fatal("zero weight should fail")
	}
}
