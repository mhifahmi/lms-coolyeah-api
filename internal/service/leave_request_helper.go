package service

import (
	"fmt"

	"github.com/mhifahmi/lms-coolyeah-api/internal/constant"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
)

func calculateDeductionType(balance *model.LeaveBalance, requestedDays int) (string, error) {
	carry := balance.CarryOverRemaining
	annual := balance.AnnualRemaining

	switch {
	case carry >= requestedDays:
		return "CARRY_OVER", nil
	case carry == 0 && annual >= requestedDays:
		return "ANNUAL", nil
	case carry+annual >= requestedDays:
		return "MIXED", nil
	default:
		return "", fmt.Errorf("saldo cuti tidak mencukupi")
	}
}

func applyDeduction(balance *model.LeaveBalance, deductionType string, requestedDays int) error {
	switch deductionType {
	case constant.DeductionCarryOver:
		if balance.CarryOverRemaining < requestedDays {
			return fmt.Errorf("saldo carry over tidak mencukupi")
		}
		balance.CarryOverRemaining -= requestedDays
	case constant.DeductionAnnual:
		if balance.AnnualRemaining < requestedDays {
			return fmt.Errorf("saldo cuti tahunan tidak mencukupi")
		}
		balance.AnnualRemaining -= requestedDays
	case constant.DeductionMixed:
		remaining := requestedDays - balance.CarryOverRemaining
		balance.CarryOverRemaining = 0
		balance.AnnualRemaining -= remaining
	default:
		return fmt.Errorf("deduction type %s tidak valid", deductionType)
	}

	return nil
}

func validateApprovalStatus(leave *model.LeaveRequest) error {
	if leave.Status != constant.StatusPending {
		return fmt.Errorf("hanya pengajuan dengan status PENDING yang dapat diproses")
	}

	return nil
}
