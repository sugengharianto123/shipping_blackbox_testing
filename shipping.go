// shipping.go
package shipping

// CalculateCost calculates the shipping cost based on weight and distance.
//return -1 if input is invalid
func CalculateCost(weight int, distance int) int64 {
	// Validate inputs
	if weight <= 0 || distance <= 0 {
		return -1
	}
	const (
		BaseLight = 10_000
		BaseHeavy = 20_000
		BaseLong  = 25_000
		RateLight = 200
		RateHeavy = 300
		RateLong  = 500
	)

	if distance > 50 {
		//long distance : special tariff, regardless of weight
		return BaseLong + int64(distance)*RateLong
	}

	//distance <= 50
	if weight <= 1000 {
		return BaseLight + int64(distance)*RateLight
	} else if weight <= 5000 {
		return BaseHeavy + int64(distance)*RateHeavy
	} else {
		// weight > 5000 out of regular service
		// can be rejected, but for simplicity we just apply heavy rate
		return BaseHeavy + int64(distance)*RateHeavy
	}
}
