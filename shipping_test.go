// shipping_test.go
package shipping

import "testing"

// === Equivalence Partitioning (EP) ===
// Partisi:
// 1. Invalid: weight ≤ 0 or distance ≤ 0
// 2. Light (1–1000g) + short distance (≤50 km)
// 3. Heavy (1001–5000g) + short distance (≤50 km)
// 4. Overweight (>5000g) + short distance (≤50 km)
// 5. Any weight + long distance (>50 km)

func TestCalculateCost_EquivalencePartitioning(t *testing.T) {
	tests := []struct {
		name     string
		weight   int
		distance int
		expected int64
	}{
		{"EP_Invalid_Weight", 0, 10, -1},
		{"EP_Invalid_Distance", 500, -5, -1},
		{"EP_Light_Short", 800, 30, 10_000 + 30*200},       // 16.000
		{"EP_Heavy_Short", 2500, 40, 20_000 + 40*300},      // 32.000
		{"EP_Overweight_Short", 6000, 20, 20_000 + 20*300}, // 26.000 → masuk else branch
		{"EP_Any_Long", 3000, 60, 25_000 + 60*500},         // 55.000
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateCost(tt.weight, tt.distance)
			if got != tt.expected {
				t.Errorf("CalculateCost(%d, %d) = %d; want %d", tt.weight, tt.distance, got, tt.expected)
			}
		})
	}
}

// === Boundary Value Analysis (BVA) ===
// Critical boundaries:
// - Weight: 0, 1, 1000, 1001, 5000, 5001
// - Distance: 0, 1, 50, 51

func TestCalculateCost_BoundaryValueAnalysis(t *testing.T) {
	tests := []struct {
		name     string
		weight   int
		distance int
		expected int64
	}{
		// Weight boundaries
		{"BVA_Weight0", 0, 10, -1},
		{"BVA_Weight1", 1, 10, 10_000 + 10*200},       // light min
		{"BVA_Weight1000", 1000, 10, 10_000 + 10*200}, // light max
		{"BVA_Weight1001", 1001, 10, 20_000 + 10*300}, // heavy min
		{"BVA_Weight5000", 5000, 10, 20_000 + 10*300}, // heavy max
		{"BVA_Weight5001", 5001, 10, 20_000 + 10*300}, // overweight → else branch

		// Distance boundaries
		{"BVA_Distance0", 500, 0, -1},
		{"BVA_Distance1", 500, 1, 10_000 + 1*200},
		{"BVA_Distance50", 2000, 50, 20_000 + 50*300}, // max short (heavy)
		{"BVA_Distance51", 2000, 51, 25_000 + 51*500}, // min long

		// Combined critical boundaries
		{"BVA_MaxShortLight", 1000, 50, 10_000 + 50*200},  // 20.000
		{"BVA_MinLongHeavy", 1001, 51, 25_000 + 51*500},   // 50.500
		{"BVA_OverweightAt50", 7000, 50, 20_000 + 50*300}, // 35.000 → short, overweight
		{"BVA_OverweightAt51", 7000, 51, 25_000 + 51*500}, // 50.500 → long, any weight
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateCost(tt.weight, tt.distance)
			if got != tt.expected {
				t.Errorf("CalculateCost(%d, %d) = %d; want %d", tt.weight, tt.distance, got, tt.expected)
			}
		})
	}
}
