package transfer

import (
	"errors"
	"strings"
)

type AccountCheck struct {
	next TransferHandler
}

func (a *AccountCheck) Check(tcx *TransferContext) error {
	cleared := strings.ReplaceAll(tcx.transfer.To, " ", "")
	if cleared != "" {
		if a.next == nil {
			return nil
		}

		return a.next.Check(tcx)
	}

	return errors.New("Account is empty")

}

func (a *AccountCheck) SetNext(next TransferHandler) {
	a.next = next
}
