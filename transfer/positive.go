package transfer

import (
	"errors"
	"fmt"
)

type PositiveCheck struct {
	next TransferHandler
}

func (p *PositiveCheck) SetNext(next TransferHandler) {
	p.next = next
}

func (p *PositiveCheck) Check(tcx *TransferContext) error {
	if tcx.transfer == nil {
		return errors.New("Empty transfer is given")
	}

	if tcx.transfer.Amount > 0 {
		if p.next == nil {
			return nil
		}

		return p.next.Check(tcx)
	}

	return fmt.Errorf("Expected amount > 0, got %d", tcx.transfer.Amount)
}
