package dto

type VisualizationData struct {
	TotalTransactions int                   `json:"total_transactions"`
	TotalRevenue      float64               `json:"total_revenue"`
	RevenueByCategory []CategoryRevenue     `json:"revenue_by_category"`
	MarketShare       []OperatorMarketShare `json:"market_share_by_operator"`
	DailyVolume       []DailyVolume         `json:"daily_volume"`
}

type CategoryRevenue struct {
	Category string  `json:"category"`
	Revenue  float64 `json:"revenue"`
}

type OperatorMarketShare struct {
	Operator string `json:"operator"`
	Count    int    `json:"count"`
}

type DailyVolume struct {
	Date  string  `json:"date"`
	Count int     `json:"count"`
	Total float64 `json:"total"`
}
