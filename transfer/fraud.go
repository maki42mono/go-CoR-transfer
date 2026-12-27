package transfer

import (
	"errors"
)

type FraudInterface interface {
	check(*TransferContext) error
}

type FraudLow struct {
}

func (f *FraudLow) check(tcx *TransferContext) error {
	tcx.state = &StateConfirmed{tcx}
	return nil
}

type FraudMedium struct {
}

func (f *FraudMedium) check(tcx *TransferContext) error {
	if tcx.state.getName() == Confirmed {
		return nil
	}

	tcx.state = &StateConfirmaionRequired{tcx}
	return errors.New("confirmation required")
}

type FraudHigh struct {
}

func (f *FraudHigh) check(tcx *TransferContext) error {
	tcx.state = &StateBlocked{tcx}
	return errors.New("suspicious transfer")
}

type FraudCheck struct {
	next TransferHandler
}

func (f *FraudCheck) Check(tcx *TransferContext) error {
	amount := tcx.transfer.Amount
	var strategy FraudInterface
	if amount <= 1000000 {
		strategy = &FraudLow{}
	} else if amount <= 3000000 {
		strategy = &FraudMedium{}
	} else {
		strategy = &FraudHigh{}
	}

	if err := strategy.check(tcx); err != nil {
		return err
	}

	if f.next == nil {
		return nil
	}

	return f.next.Check(tcx)
}

func (f *FraudCheck) SetNext(next TransferHandler) {
	f.next = next
}
