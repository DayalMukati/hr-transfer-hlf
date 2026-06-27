package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for a beneficiary registry with fund transfer
type SmartContract struct {
	contractapi.Contract
}

// Account represents a beneficiary account in the registry.
// Balance is stored in integer minor units (paise) to avoid floating-point errors.
type Account struct {
	AccountID string `json:"AccountID"`
	Owner     string `json:"Owner"`
	Balance   int    `json:"Balance"`
	Status    string `json:"Status"`
}

const (
	statusActive = "ACTIVE"
	statusFrozen = "FROZEN"
)

// CreateAccount registers a new ACTIVE account with an opening balance.
func (s *SmartContract) CreateAccount(ctx contractapi.TransactionContextInterface, accountID string, owner string, openingBalance int) error {
	if openingBalance < 0 {
		return fmt.Errorf("opening balance cannot be negative")
	}

	existing, err := ctx.GetStub().GetState(accountID)
	if err != nil {
		return fmt.Errorf("failed to read from world state: %v", err)
	}
	if existing != nil {
		return fmt.Errorf("account %s already exists", accountID)
	}

	account := Account{
		AccountID: accountID,
		Owner:     owner,
		Balance:   openingBalance,
		Status:    statusActive,
	}
	return putAccount(ctx, &account)
}

// GetAccount returns the account identified by accountID.
func (s *SmartContract) GetAccount(ctx contractapi.TransactionContextInterface, accountID string) (*Account, error) {
	data, err := ctx.GetStub().GetState(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if data == nil {
		return nil, fmt.Errorf("account %s does not exist", accountID)
	}

	var account Account
	if err := json.Unmarshal(data, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// TransferFunds atomically debits `amount` from `fromID` and credits it to `toID`.
func (s *SmartContract) TransferFunds(ctx contractapi.TransactionContextInterface, fromID string, toID string, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}
	if fromID == toID {
		return fmt.Errorf("cannot transfer to the same account")
	}

	from, err := s.GetAccount(ctx, fromID)
	if err != nil {
		return err
	}
	to, err := s.GetAccount(ctx, toID)
	if err != nil {
		return err
	}

	if from.Status != statusActive {
		return fmt.Errorf("source account %s is not ACTIVE (status: %s)", fromID, from.Status)
	}
	if to.Status != statusActive {
		return fmt.Errorf("destination account %s is not ACTIVE (status: %s)", toID, to.Status)
	}
	if from.Balance < amount {
		return fmt.Errorf("insufficient balance in account %s: have %d, need %d", fromID, from.Balance, amount)
	}

	from.Balance -= amount
	to.Balance += amount

	if err := putAccount(ctx, from); err != nil {
		return err
	}
	return putAccount(ctx, to)
}

// FreezeAccount sets an account's status to FROZEN.
func (s *SmartContract) FreezeAccount(ctx contractapi.TransactionContextInterface, accountID string) error {
	account, err := s.GetAccount(ctx, accountID)
	if err != nil {
		return err
	}
	account.Status = statusFrozen
	return putAccount(ctx, account)
}

// GetBalance returns the balance (in paise) of the given account.
func (s *SmartContract) GetBalance(ctx contractapi.TransactionContextInterface, accountID string) (int, error) {
	account, err := s.GetAccount(ctx, accountID)
	if err != nil {
		return 0, err
	}
	return account.Balance, nil
}

// --- helpers ---

func putAccount(ctx contractapi.TransactionContextInterface, account *Account) error {
	bytes, err := json.Marshal(account)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(account.AccountID, bytes)
}

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		panic("Error creating transfer chaincode: " + err.Error())
	}

	if err := chaincode.Start(); err != nil {
		panic("Error starting transfer chaincode: " + err.Error())
	}
}
