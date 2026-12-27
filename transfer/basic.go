package transfer

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type ClientType string

const (
	Standard ClientType = "standard"
	Premium  ClientType = "premium"
	VIP      ClientType = "vip"
)

type FraudStatus string

const (
	Confirmed            FraudStatus = "confirmed"
	ToReview             FraudStatus = "to review"
	ConfirmationRequired FraudStatus = "confirmation required"
	BLocked              FraudStatus = "blocked"
)

var AllowedClientTypes = []ClientType{
	Standard,
	Premium,
	VIP,
}

func Convert(amount int64) string {
	p := message.NewPrinter(language.Russian)
	m := p.Sprintf("%.2f", float64(amount)/100.)
	return strings.ReplaceAll(m, "\u00a0", " ")
}

type Account struct {
	ID      string
	Type    ClientType
	Balance int64
}

type Transfer struct {
	To     string
	Amount int64
}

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
	status   FraudStatus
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
		return &TransferContext{transfer, sender, 0, strategy, 0, ToReview}, nil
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
