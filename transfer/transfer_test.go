package transfer_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/maki42mono/go-CoR-transfer/transfer"
)

func createFullChain() transfer.TransferHandler {
	balanceCheck := &transfer.BalanceCheck{}
	fraudCheck := &transfer.FraudCheck{}
	fraudCheck.SetNext(balanceCheck)
	feeCheck := &transfer.FeeCheck{}
	feeCheck.SetNext(fraudCheck)
	limitCheck := &transfer.LimitCheck{}
	limitCheck.SetNext(feeCheck)
	clientCheck := &transfer.ClientCheck{}
	clientCheck.SetNext(limitCheck)
	accountCheck := &transfer.AccountCheck{}
	accountCheck.SetNext(clientCheck)
	pos := &transfer.PositiveCheck{}
	pos.SetNext(accountCheck)

	return pos
}

func TestConvert(t *testing.T) {
	type test struct {
		amount   int64
		expected string
	}

	tests := []test{
		{
			500000,
			"5 000,00",
		},
		{
			99999,
			"999,99",
		},
		{
			444444444,
			"4 444 444,44",
		},

		{
			1100,
			"11,00",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("convert-%d", i+1), func(t *testing.T) {
			if got := transfer.Convert(tt.amount); got != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestTransferTwise(t *testing.T) {
	a := &transfer.Account{"Denis", transfer.Premium, 1000}
	t1 := &transfer.Transfer{"Alla", 600}
	t2 := &transfer.Transfer{"Inna", 14}
	checks := createFullChain()
	ctx, _ := transfer.NewTransferContext(t1, a)
	checks.Check(ctx)
	b1 := a.Balance
	ctx, _ = transfer.NewTransferContext(t2, a)
	checks.Check(ctx)
	ctx.Transfer()
	if b2 := a.Balance; b1 == b2 {
		t.Error("Balance didn't changed after several transactions")
	}
}

func TestOverload(t *testing.T) {
	a := &transfer.Account{"Denis", transfer.Premium, 1000}
	tr := &transfer.Transfer{"Alla", math.MaxInt64}
	b1 := a.Balance
	checks := &transfer.FeeCheck{}
	ctx, _ := transfer.NewTransferContext(tr, a)
	err := checks.Check(ctx)
	if err == nil || err.Error() != "Integer overload" {
		t.Error("Expected integer overload")
	}

	if a.Balance != b1 {
		t.Error("Expected no balance change")
	}

	standart := &transfer.StandartStrategy{}
	if _, err = standart.GetFee(math.MaxInt64); err == nil {
		t.Error("Expected integer overload but Standart fee")
	}

	premium := &transfer.PremiumStrategy{}
	if _, err = premium.GetFee(math.MaxInt64); err == nil {
		t.Error("Expected integer overload but Premium fee")
	}
}

func TestChain(t *testing.T) {
	type test struct {
		name            string
		sender          *transfer.Account
		transfer        *transfer.Transfer
		expectedErrMsg  string
		expectedFee     string
		expectedTotal   string
		expectedBalance string
	}

	testsSet := []test{
		{
			name:            "limit error Premium",
			sender:          &transfer.Account{"Denis", transfer.Premium, 10},
			transfer:        &transfer.Transfer{"Alla", 10000},
			expectedErrMsg:  "Total 100,50 more then balance 0,10",
			expectedBalance: "0,10",
		},
		{
			name:            "OK",
			sender:          &transfer.Account{"Denis", transfer.Premium, 1000},
			transfer:        &transfer.Transfer{"Alla", 600},
			expectedFee:     "0,03",
			expectedTotal:   "6,03",
			expectedBalance: "3,97",
		},
		{
			name:        "standart round up",
			sender:      &transfer.Account{"Denis", transfer.Standard, 1000},
			transfer:    &transfer.Transfer{"Alla", 105},
			expectedFee: "0,03",
		},
		{
			name:        "standart round none",
			sender:      &transfer.Account{"Denis", transfer.Standard, 1000},
			transfer:    &transfer.Transfer{"Alla", 103},
			expectedFee: "0,03",
		},
		{
			name:        "premium round up",
			sender:      &transfer.Account{"Denis", transfer.Standard, 1000},
			transfer:    &transfer.Transfer{"Alla", 101},
			expectedFee: "0,03",
		},
		{
			name:           "empty account",
			sender:         &transfer.Account{"Denis", transfer.Premium, 13},
			transfer:       &transfer.Transfer{Amount: 600},
			expectedErrMsg: "Account is empty",
		},
		{
			name:           "<=0",
			sender:         &transfer.Account{"Denis", transfer.Premium, 5},
			transfer:       &transfer.Transfer{To: "Alla"},
			expectedErrMsg: "Expected amount > 0, got 0",
		},
		{
			name:           "incorrect type",
			sender:         &transfer.Account{"Denis", transfer.ClientType("not supported"), 5},
			transfer:       &transfer.Transfer{"Alla", 600},
			expectedErrMsg: "Unkown client type given: not supported",
		},
		{
			name:           "limit error",
			sender:         &transfer.Account{"Denis", transfer.Standard, 1500000},
			transfer:       &transfer.Transfer{"Alla", 5000001},
			expectedErrMsg: "Limit 50 000,00 exeeded, gived: 50 000,01",
		},
		{
			name:           "limit error Premium",
			sender:         &transfer.Account{"Denis", transfer.Premium, 5555555555555},
			transfer:       &transfer.Transfer{"Alla", 20000001},
			expectedErrMsg: "Limit 200 000,00 exeeded, gived: 200 000,01",
		},
		{
			name:            "AI-1",
			sender:          &transfer.Account{"Denis", transfer.Standard, 1500000},
			transfer:        &transfer.Transfer{"Alla", 1000000},
			expectedFee:     "200,00",
			expectedBalance: "4 800,00",
		},
		{
			name:            "AI-2",
			sender:          &transfer.Account{"Denis", transfer.Premium, 1500000},
			transfer:        &transfer.Transfer{"Alla", 1000000},
			expectedFee:     "50,00",
			expectedBalance: "4 950,00",
		},
		{
			name:            "AI-3",
			sender:          &transfer.Account{"Denis", transfer.VIP, 1500000},
			transfer:        &transfer.Transfer{"Alla", 1000000},
			expectedFee:     "0,00",
			expectedBalance: "5 000,00",
		},
		{
			name:            "AI-4",
			sender:          &transfer.Account{"Denis", transfer.Standard, 1020000},
			transfer:        &transfer.Transfer{"Alla", 1000000},
			expectedFee:     "200,00",
			expectedBalance: "0,00",
		},
		{
			name:           "AI-5",
			sender:         &transfer.Account{"Denis", transfer.Standard, 6000000},
			transfer:       &transfer.Transfer{"Alla", 5000000},
			expectedErrMsg: "suspicious transfer",
		},
		{
			name:            "AI-6",
			sender:          &transfer.Account{"Denis", transfer.Premium, 10000},
			transfer:        &transfer.Transfer{"Alla", 1},
			expectedFee:     "0,01",
			expectedBalance: "99,98",
		},
		{
			name:           "AI error 8",
			sender:         &transfer.Account{"Denis", transfer.Premium, 10000},
			transfer:       &transfer.Transfer{"Alla", -1},
			expectedErrMsg: "Expected amount > 0, got -1",
		},
		{
			name:           "AI error 10",
			sender:         &transfer.Account{"Denis", transfer.Premium, 10000},
			transfer:       &transfer.Transfer{"    ", 12},
			expectedErrMsg: "Account is empty",
		},
		{
			name:           "limit error VIP",
			sender:         &transfer.Account{"Denis", transfer.VIP, 5555555555555},
			transfer:       &transfer.Transfer{"Alla", 100000001},
			expectedErrMsg: "Limit 1 000 000,00 exeeded, gived: 1 000 000,01",
		},
		{
			name:           "AI error 15",
			sender:         &transfer.Account{"Denis", transfer.Standard, 1010000},
			transfer:       &transfer.Transfer{"Alla", 1000000},
			expectedErrMsg: "Total 10 200,00 more then balance 10 100,00",
		},
		{
			name:           "AI error 16",
			sender:         &transfer.Account{"Denis", transfer.Premium, 1004999},
			transfer:       &transfer.Transfer{"Alla", 1000000},
			expectedErrMsg: "Total 10 050,00 more then balance 10 049,99",
		},
		{
			name:            "Standard, 5 000 ₽",
			sender:          &transfer.Account{"Denis", transfer.Standard, 10000000},
			transfer:        &transfer.Transfer{"Alla", 500000},
			expectedBalance: "94 900,00",
		},
		{
			name:            "Premium, 10 000 ₽",
			sender:          &transfer.Account{"Denis", transfer.Premium, 10000000},
			transfer:        &transfer.Transfer{"Alla", 1000000},
			expectedBalance: "89 950,00",
		},
		{
			name:           "VIP, 30 000 ₽",
			sender:         &transfer.Account{"Denis", transfer.VIP, 10000000},
			transfer:       &transfer.Transfer{"Alla", 3000000},
			expectedErrMsg: "confirmation required",
		},
		{
			name:           "VIP, 30 001 ₽",
			sender:         &transfer.Account{"Denis", transfer.VIP, 10000000},
			transfer:       &transfer.Transfer{"Alla", 3000001},
			expectedErrMsg: "suspicious transfer",
		},
		{
			name:           "Standard, Standard, 60 000 ₽",
			sender:         &transfer.Account{"Denis", transfer.Standard, 10000000},
			transfer:       &transfer.Transfer{"Alla", 6000000},
			expectedErrMsg: "Limit 50 000,00 exeeded, gived: 60 000,00",
		},
	}

	for _, tt := range testsSet {
		t.Run(tt.name, func(t *testing.T) {
			tcx, err := transfer.NewTransferContext(tt.transfer, tt.sender)
			chain := createFullChain()
			gorErrMsg := ""
			if err != nil {
				if err.Error() != tt.expectedErrMsg {
					t.Fatal(err.Error())
				}
				return
			}
			if err = chain.Check(tcx); err != nil {
				gorErrMsg = err.Error()
			} else {
				err = tcx.Transfer()
			}
			if gorErrMsg != tt.expectedErrMsg {
				t.Fatalf("Expected an error:\n%s\ngot\n%s", tt.expectedErrMsg, gorErrMsg)
			}

			// err = tcx.Confirm()

			if got := transfer.Convert(tcx.GetFee()); tt.expectedFee != "" && got != tt.expectedFee {
				t.Fatalf("Expected fee %s; got %s", tt.expectedFee, got)
			}

			if got := transfer.Convert(tcx.GetTotal()); tt.expectedTotal != "" && got != tt.expectedTotal {
				t.Fatalf("Expected total %s; got %s", tt.expectedTotal, got)
			}

			if got := transfer.Convert(tcx.GetSender().Balance); tt.expectedBalance != "" && got != tt.expectedBalance {
				t.Fatalf("Expected balance %s; got %s", tt.expectedBalance, got)
			}
		})
	}
}

func TestTransfer(t *testing.T) {
	chain := createFullChain()
	ctx, err := transfer.NewTransferContext(
		&transfer.Transfer{"Anna", 3000000},
		&transfer.Account{"1", transfer.Standard, 4000000},
	)

	if err != nil {
		t.Fatal(err.Error())
	}

	if err = chain.Check(ctx); err.Error() != string(transfer.ConfirmationRequired) {
		t.Fatal(err.Error())
	}

	if state := ctx.GetState(); state != transfer.ConfirmationRequired {
		t.Fatalf("Expected %s, got %s", string(transfer.ConfirmationRequired), string(state))
	}

	if err = ctx.Transfer(); err.Error() != "Need being confirmed to transfer, got confirmation required" {
		t.Fatal(err.Error())
	}

	if err = ctx.Confirm(); err != nil {
		t.Fatalf("Confirmation failed: %s", err.Error())
	}

	if err = ctx.Transfer(); err != nil {
		t.Fatalf("Transfer failed: %s", err.Error())
	}

	if err = ctx.Transfer(); err.Error() != "Need being confirmed to transfer, got completed" {
		t.Fatalf("Transfer failed: %s", err.Error())
	}

	if total := ctx.GetTotal(); total != 3060000 {
		t.Errorf("Expected total 3060000, got %d", total)
	}

	if fee := ctx.GetFee(); fee != 60000 {
		t.Errorf("Expected fee 60000, got %d", fee)
	}

	if balance := ctx.GetSender().Balance; balance != 940000 {
		t.Errorf("Expected balance 940000, got %d", balance)
	}

	if state := ctx.GetState(); state != "completed" {
		t.Errorf("Expected state completed, got %s", state)
	}
}
