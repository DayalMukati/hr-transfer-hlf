package main

import (
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for a beneficiary registry with fund transfer
type SmartContract struct {
	contractapi.Contract
}

// Account represents a beneficiary account in the registry.
// Balance is stored in integer minor units (paise) to avoid floating-point errors.
type Account struct {
	AccountID string `json:"AccountID"` // unique account id, e.g. "acc1"
	Owner     string `json:"Owner"`     // account holder name
	Balance   int    `json:"Balance"`   // balance in paise (e.g. 1000 = ten rupees)
	Status    string `json:"Status"`    // ACTIVE | FROZEN
}

// CreateAccount registers a new ACTIVE account with an opening balance.
// It must fail if the account already exists or if openingBalance is negative.
func (s *SmartContract) CreateAccount(ctx contractapi.TransactionContextInterface, accountID string, owner string, openingBalance int) error {

	return nil
}

// GetAccount returns the account identified by accountID.
// It must fail if the account does not exist.
func (s *SmartContract) GetAccount(ctx contractapi.TransactionContextInterface, accountID string) (*Account, error) {

	return nil, nil
}

// TransferFunds atomically debits `amount` from the `fromID` account and credits it
// to the `toID` account. It must fail if either account does not exist, if either
// account is FROZEN, if amount <= 0, or if the source has insufficient balance.
func (s *SmartContract) TransferFunds(ctx contractapi.TransactionContextInterface, fromID string, toID string, amount int) error {

	return nil
}

// FreezeAccount sets an account's status to FROZEN.
// It must fail if the account does not exist.
func (s *SmartContract) FreezeAccount(ctx contractapi.TransactionContextInterface, accountID string) error {

	return nil
}

// GetBalance returns the balance (in paise) of the given account.
// It must fail if the account does not exist.
func (s *SmartContract) GetBalance(ctx contractapi.TransactionContextInterface, accountID string) (int, error) {

	return 0, nil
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
