package transfer

import "fmt"

type LimitCheck struct {
	next TransferHandler
}

func (l *LimitCheck) Check(tcx *TransferContext) error {
	if limit := tcx.strategy.getLimit(); limit < tcx.transfer.Amount {
		return fmt.Errorf("Limit %s exeeded, gived: %s", Convert(limit), Convert(tcx.transfer.Amount))
	}

	if l.next == nil {
		return nil
	}

	return l.next.Check(tcx)
}

func (l *LimitCheck) SetNext(next TransferHandler) {
	l.next = next
}
