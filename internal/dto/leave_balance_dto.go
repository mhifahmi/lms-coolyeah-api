package dto

type LeaveBalanceDTO struct {
	AnnualRemaining    int `json:"annual_remaining"`
	CarryOverRemaining int `json:"carry_over_remaining"`
}
