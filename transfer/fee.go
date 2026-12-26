package transfer

import (
	"errors"
	"math"
)

type FeeCheck struct {
	next TransferHandler
}

func (f *FeeCheck) Check(tcx *TransferContext) error {
	fee, err := tcx.strategy.GetFee(tcx.transfer.Amount)
	if err != nil {
		return err
	}

	if amount := tcx.transfer.Amount; amount > math.MaxInt64-fee {
		return errors.New("Integer overload")
	}

	tcx.fee = fee
	if f.next == nil {
		return nil
	}

	return f.next.Check(tcx)
}

func (l *FeeCheck) SetNext(next TransferHandler) {
	l.next = next
}
