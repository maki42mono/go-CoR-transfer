package transfer

import "errors"

type TransferState string

const (
	Confirmed            TransferState = "confirmed"
	ConfirmationRequired TransferState = "confirmation required"
	Blocked              TransferState = "blocked"
	Completed            TransferState = "completed"
)

type StateInterface interface {
	confirm() error
	transfer() error
	getName() TransferState
}

type StateConfirmaionRequired struct {
	transferContext *TransferContext
}

type StateConfirmed struct {
	transferContext *TransferContext
}

type StateCompleted struct {
	transferContext *TransferContext
}

type StateBlocked struct {
	transferContext *TransferContext
}

func (s *StateConfirmaionRequired) confirm() error {
	s.transferContext.state = &StateConfirmed{s.transferContext}

	return nil
}

func (s *StateConfirmaionRequired) transfer() error {
	return errors.New("Cannot transfer, confirmatuon required")
}

func (s *StateConfirmaionRequired) getName() TransferState {
	return ConfirmationRequired
}

func (s *StateConfirmed) confirm() error {
	return errors.New("Is already confirmed")
}

func (s *StateConfirmed) transfer() error {
	s.transferContext.state = &StateCompleted{s.transferContext}

	return nil
}

func (s *StateConfirmed) getName() TransferState {
	return Confirmed
}

func (s *StateCompleted) confirm() error {
	return errors.New("Is already compleated")
}

func (s *StateCompleted) transfer() error {
	return errors.New("Is already compleated")
}

func (s *StateCompleted) getName() TransferState {
	return Completed
}

func (s *StateBlocked) confirm() error {
	return errors.New("Blocked")
}

func (s *StateBlocked) transfer() error {
	return errors.New("Blocked")
}

func (s *StateBlocked) getName() TransferState {
	return Blocked
}
