package transfer

import (
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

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
