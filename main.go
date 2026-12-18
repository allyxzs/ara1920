package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printResult(res Result) {
	for _, it := range res.Items {
		flag := "safe"
		if !it.Safe {
			flag = fmt.Sprintf("WARNING below safety minimum %.0f C", it.SafeMinC)
		}
		fmt.Printf("%-16s %-8s zone %-10s %-9s %-12s target %.0f C pull %.0f C · cook %.0f min · rest %.0f min · %.1f servings · %s\n",
			it.Cut, it.Animal, it.Zone, it.Method, it.Doneness, it.TargetC, it.PullC, it.CookMin, it.RestMin, it.Servings, flag)
	}
	fmt.Printf("total %.2f kg · longest cook %.0f min · %d safety warning(s)\n",
		res.TotalWeightG/1000, res.LongestCookMin, res.Warnings)
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1920 " + version)
	case "demo":
		fmt.Println("ARA 1920 — Meat Cuts Atlas (demo, 2026-12-18)")
		res, err := Analyze(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "atlas":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1920 atlas exemplo/cortes.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req Request
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := Analyze(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := Analyze(DemoRequest())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("grafico written to " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1920 [demo|atlas <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
