package transfer

import (
	"fmt"
)

type ClientCheck struct {
	next TransferHandler
}

func (c *ClientCheck) SetNext(next TransferHandler) {
	c.next = next
}

func (c *ClientCheck) Check(tcx *TransferContext) error {
	currentType := ClientType("")
	if tcx.sender != nil {
		currentType = tcx.sender.Type
	}

	for _, v := range AllowedClientTypes {
		if tcx.sender != nil && v == currentType {
			if c.next == nil {
				return nil
			}

			return c.next.Check(tcx)
		}
	}

	return fmt.Errorf("Client type {%s} is not allowed", currentType)

}
