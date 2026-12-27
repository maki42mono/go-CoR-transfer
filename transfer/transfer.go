package transfer

import (
	"errors"
	"fmt"
)

type TransferHandler interface {
	Check(*TransferContext) error
	SetNext(TransferHandler)
}

type ClientStrategy interface {
	GetFee(int64) (int64, error)
	getLimit() int64
}

type TransferContext struct {
	transfer *Transfer
	sender   *Account
	fee      int64
	strategy ClientStrategy
	total    int64
	state    StateInterface
}

func NewTransferContext(transfer *Transfer, sender *Account) (*TransferContext, error) {
	if sender == nil {
		return nil, errors.New("Empty user is given")
	}

	strategyMap := map[ClientType]ClientStrategy{
		Standard: &StandartStrategy{},
		Premium:  &PremiumStrategy{},
		VIP:      &VipStrategy{},
	}

	if strategy, ok := strategyMap[sender.Type]; ok {
		tcx := &TransferContext{
			transfer: transfer,
			sender:   sender,
			fee:      0,
			strategy: strategy,
		}
		tcx.state = &StateConfirmaionRequired{tcx}
		return tcx, nil
	}

	return nil, fmt.Errorf("Unkown client type given: %s", sender.Type)
}

func (t *TransferContext) GetFee() int64 {
	return t.fee
}

func (t *TransferContext) GetTotal() int64 {
	return t.total
}

func (t *TransferContext) GetSender() *Account {
	return t.sender
}

func (t *TransferContext) Confirm() error {
	return t.state.confirm()
}

func (t *TransferContext) Transfer() error {
	if state := t.state.getName(); state != Confirmed {
		return fmt.Errorf("Need being confirmed to transfer, got %s", string(state))
	}

	total := t.transfer.Amount + t.fee
	t.total = total
	t.sender.Balance -= total
	t.state = &StateCompleted{t}
	return nil
}

func (t *TransferContext) GetState() TransferState {
	return t.state.getName()
}
