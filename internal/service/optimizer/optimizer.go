package service

import (
	"load/internal/model"
	"math"
	"sort"
	"time"
)

type bestResult struct {
	payout int64
	weight int64
	volume int64
	ids    []string
}

func Optimize(req model.OptimizeRequest) model.OptimizeResponse {
	numOrders := len(req.Orders)

	if numOrders == 0 {
		return emptyResponse(req.Truck.ID)
	}

	orders := make([]model.Order, numOrders)
	copy(orders, req.Orders)

	// Better pruning: high payout first
	sort.Slice(orders, func(i, j int) bool {
		return orders[i].PayoutCents > orders[j].PayoutCents
	})

	remain := buildRemainPayout(orders)

	best := bestResult{}
	chosenIDs := []string{}
	selectedOrders := []model.Order{}

	var dfs func(
		idx int,
		payout int64,
		weight int64,
		volume int64,
		origin string,
		destination string,
		hasHazmat bool,
	)

	dfs = func(
		idx int,
		payout int64,
		weight int64,
		volume int64,
		origin string,
		destination string,
		hasHazmat bool,
	) {
		// Update best answer
		if payout > best.payout {
			best = bestResult{
				payout: payout,
				weight: weight,
				volume: volume,
				ids:    append([]string{}, chosenIDs...),
			}
		}

		if idx == numOrders {
			return
		}

		// Prune if impossible to beat best possible answer
		if payout+remain[idx] <= best.payout {
			return
		}

		// ----------------------------- Option 1: Skip current order -------------------------------- //
		dfs(
			idx+1,
			payout,
			weight,
			volume,
			origin,
			destination,
			hasHazmat,
		)

		// ----------------------------- Option 2: Take current order -------------------------------- //
		currentOrder := orders[idx]

		if !isValidDates(currentOrder) {
			return
		}

		if !isValidRoute(origin, destination, currentOrder) {
			return
		}

		if !isValidHazmat(hasHazmat, len(chosenIDs), currentOrder) {
			return
		}

		// The problem statement has some ambiguity hence not putting the overlapping dates logic
		// ASSUMPTION: the max start date should be less than equal to the min delivery date.
		if hasDateConflict(currentOrder, selectedOrders) {
			return
		}

		newWeight := weight + currentOrder.WeightLbs
		newVolume := volume + currentOrder.VolumeCuft

		if !isValidCapacity(newWeight, newVolume, req.Truck) {
			return
		}

		nextOrigin := origin
		nextDestination := destination

		if nextOrigin == "" {
			nextOrigin = currentOrder.Origin
			nextDestination = currentOrder.Destination
		}

		chosenIDs = append(chosenIDs, currentOrder.ID)
		selectedOrders = append(selectedOrders, currentOrder)

		dfs(
			idx+1,
			payout+currentOrder.PayoutCents,
			newWeight,
			newVolume,
			nextOrigin,
			nextDestination,
			hasHazmat || currentOrder.IsHazmat,
		)

		// Backtrack
		chosenIDs = chosenIDs[:len(chosenIDs)-1]
		selectedOrders = selectedOrders[:len(selectedOrders)-1]
	}

	dfs(0, 0, 0, 0, "", "", false)

	return model.OptimizeResponse{
		TruckID:                  req.Truck.ID,
		SelectedOrderIDs:         best.ids,
		TotalPayoutCents:         best.payout,
		TotalWeightLbs:           best.weight,
		TotalVolumeCuft:          best.volume,
		UtilizationWeightPercent: round(float64(best.weight) * 100 / float64(req.Truck.MaxWeightLbs)),
		UtilizationVolumePercent: round(float64(best.volume) * 100 / float64(req.Truck.MaxVolumeCuft)),
	}
}

// -------------------------------- Helper Functions -------------------------------- //

func buildRemainPayout(orders []model.Order) []int64 {
	numOrders := len(orders)
	remain := make([]int64, numOrders+1)

	for i := numOrders - 1; i >= 0; i-- {
		remain[i] = remain[i+1] + orders[i].PayoutCents
	}

	return remain
}

func isValidDates(order model.Order) bool {
	pickup, err1 := time.Parse("2006-01-02", order.PickupDate)
	delivery, err2 := time.Parse("2006-01-02", order.DeliveryDate)

	return err1 == nil &&
		err2 == nil &&
		!pickup.After(delivery)
}

func isValidRoute(origin, destination string, order model.Order) bool {
	if origin == "" {
		return true
	}

	return origin == order.Origin &&
		destination == order.Destination
}

func isValidCapacity(weight, volume int64, truck model.Truck) bool {
	return weight <= truck.MaxWeightLbs &&
		volume <= truck.MaxVolumeCuft
}

// Assumption: Hazmat must travel alone
func isValidHazmat(hasHazmat bool, chosenCount int, order model.Order) bool {
	if hasHazmat {
		return false
	}

	if order.IsHazmat && chosenCount > 0 {
		return false
	}

	return true
}

// DOUBT: (we simplify: pickup date ≤ delivery
// date for all, and no overlapping time conflicts for now) - what does no overlapping time conflicts refer to? If I assume that no 2 shipments should be during the same days since days are overlapping
// then it kills the point of sending mulitple shipments together.

func hasDateConflict(order model.Order, selected []model.Order) bool {
	p1, _ := time.Parse("2006-01-02", order.PickupDate)
	d1, _ := time.Parse("2006-01-02", order.DeliveryDate)

	for _, s := range selected {
		p2, _ := time.Parse("2006-01-02", s.PickupDate)
		d2, _ := time.Parse("2006-01-02", s.DeliveryDate)

		// pickup of current order is after delivery of an existing order, || delivery of current order is after pickup of an existing order,
		if p1.After(d2) || p2.After(d1) {
			return true
		}
	}

	return false
}

func round(v float64) float64 {
	return math.Round(v*100) / 100
}

func emptyResponse(truckID string) model.OptimizeResponse {
	return model.OptimizeResponse{
		TruckID:                  truckID,
		SelectedOrderIDs:         []string{},
		TotalPayoutCents:         0,
		TotalWeightLbs:           0,
		TotalVolumeCuft:          0,
		UtilizationWeightPercent: 0,
		UtilizationVolumePercent: 0,
	}
}
