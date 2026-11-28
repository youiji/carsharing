package models

import "carsharing/internal/util"

type Stats struct {
	UsersByRole     map[string]int
	CarsByStatus    map[string]int
	RentalsByStatus map[string]int
	AvgWaitMinutes  *float64 // nil, если ни одна поездка не начиналась
	RevenueByTariff []TariffRevenue
}

type TariffRevenue struct {
	Tariff       string
	RentalsCount int
	Revenue      util.Money
}
