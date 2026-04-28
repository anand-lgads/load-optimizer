package model

type Truck struct {
	ID            string `json:"id"`
	MaxWeightLbs  int64  `json:"max_weight_lbs"`
	MaxVolumeCuft int64  `json:"max_volume_cuft"`
}

type Order struct {
	ID           string `json:"id"`
	PayoutCents  int64  `json:"payout_cents"`
	WeightLbs    int64  `json:"weight_lbs"`
	VolumeCuft   int64  `json:"volume_cuft"`
	Origin       string `json:"origin"`
	Destination  string `json:"destination"`
	PickupDate   string `json:"pickup_date"`
	DeliveryDate string `json:"delivery_date"`
	IsHazmat     bool   `json:"is_hazmat"`
}

type OptimizeRequest struct {
	Truck  Truck   `json:"truck"`
	Orders []Order `json:"orders"`
}

type OptimizeResponse struct {
	TruckID                  string   `json:"truck_id"`
	SelectedOrderIDs         []string `json:"selected_order_ids"`
	TotalPayoutCents         int64    `json:"total_payout_cents"`
	TotalWeightLbs           int64    `json:"total_weight_lbs"`
	TotalVolumeCuft          int64    `json:"total_volume_cuft"`
	UtilizationWeightPercent float64  `json:"utilization_weight_percent"`
	UtilizationVolumePercent float64  `json:"utilization_volume_percent"`
}
