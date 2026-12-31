package main

import (
	"math"
	"testing"
)

const eps = 1e-9

// Curves to run every property test against.
var testCurves = []struct {
	name  string
	curve DropCurve
}{
	{"default", DropCurve{PMax: 0.90, PFloor: 0.05, MinLvl: 30, MaxLvl: 650, Tau: 150}},
	{"ten percent floor", DropCurve{PMax: 0.90, PFloor: 0.10, MinLvl: 30, MaxLvl: 650, Tau: 150}},
	{"steep", DropCurve{PMax: 0.90, PFloor: 0.05, MinLvl: 30, MaxLvl: 650, Tau: 40}},
	{"gentle", DropCurve{PMax: 0.90, PFloor: 0.05, MinLvl: 30, MaxLvl: 650, Tau: 600}},
}

func TestChanceBounds(t *testing.T) {
	for _, tc := range testCurves {
		t.Run(tc.name, func(t *testing.T) {
			for level := 1; level <= 700; level++ {
				got := tc.curve.Chance(level)
				if got < tc.curve.PFloor-eps {
					t.Errorf("level %d: chance %.12f is below floor %.4f", level, got, tc.curve.PFloor)
				}
				if got > tc.curve.PMax+eps {
					t.Errorf("level %d: chance %.12f exceeds max %.4f", level, got, tc.curve.PMax)
				}
			}
		})
	}
}

func TestChanceMonotonicNonIncreasing(t *testing.T) {
	for _, tc := range testCurves {
		t.Run(tc.name, func(t *testing.T) {
			prev := tc.curve.Chance(1)
			for level := 2; level <= 700; level++ {
				got := tc.curve.Chance(level)
				if got > prev+eps {
					t.Errorf("level %d: chance %.12f rose above level %d (%.12f)", level, got, level-1, prev)
				}
				prev = got
			}
		})
	}
}

func TestChanceKnownValues(t *testing.T) {
	c := DropCurve{PMax: 0.90, PFloor: 0.05, MinLvl: 30, MaxLvl: 650, Tau: 150}
	tests := []struct {
		name  string
		level int
		want  float64
	}{
		{"below min is clamped to PMax", 1, 0.90},
		{"at min level", 30, 0.90},
		{"level 100", 100, 0.05 + 0.85*math.Exp(-70.0/150.0)},
		{"level 400", 400, 0.05 + 0.85*math.Exp(-370.0/150.0)},
		{"at max level", 650, 0.05 + 0.85*math.Exp(-620.0/150.0)},
		{"above max is clamped to max level", 700, 0.05 + 0.85*math.Exp(-620.0/150.0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.Chance(tt.level); math.Abs(got-tt.want) > eps {
				t.Errorf("Chance(%d) = %.12f, want %.12f", tt.level, got, tt.want)
			}
		})
	}
}

func TestSolveTauHitsTarget(t *testing.T) {
	tests := []struct {
		name   string
		pMax   float64
		pFloor float64
		pEnd   float64
		minLvl int
		maxLvl int
	}{
		{"8% at top", 0.90, 0.05, 0.08, 30, 650},
		{"6% at top", 0.90, 0.05, 0.06, 30, 650},
		{"10% at top", 0.90, 0.05, 0.10, 30, 650},
		{"20% at top", 0.90, 0.05, 0.20, 30, 650},
		{"different range", 0.95, 0.10, 0.12, 1, 300},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tau := SolveTau(tt.pMax, tt.pFloor, tt.pEnd, tt.minLvl, tt.maxLvl)
			c := DropCurve{PMax: tt.pMax, PFloor: tt.pFloor, MinLvl: tt.minLvl, MaxLvl: tt.maxLvl, Tau: tau}
			got := c.Chance(tt.maxLvl)
			if math.Abs(got-tt.pEnd) > eps {
				t.Errorf("tau=%.6f: Chance(MaxLvl) = %.12f, want %.12f", tau, got, tt.pEnd)
			}
		})
	}
}
