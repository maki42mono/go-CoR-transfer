package transfer

import "fmt"

type BalanceCheck struct {
	next TransferHandler
}

func (b *BalanceCheck) Check(tcx *TransferContext) error {
	total := tcx.transfer.Amount + tcx.fee
	if total > tcx.sender.Balance {
		return fmt.Errorf("Total %s more then balance %s", Convert(total), Convert(tcx.sender.Balance))
	}

	// tcx.total = total
	// tcx.sender.Balance -= total

	if b.next == nil {
		return nil
	}
	return b.next.Check(tcx)
}

func (b *BalanceCheck) SetNext(next TransferHandler) {
	b.next = next
}
