package wallet

import "errors"

// ============================================================================
// PHASE 2: PACKAGES, MODULES & PROJECT STRUCTURE
// TOPIC: CUSTOM PACKAGE, WALLET OPERATIONS & VISIBILITY
// FILE: wallet/wallet.go
// ============================================================================

// Package-level variable.
//
// This variable belongs to the wallet package.
// It can be accessed by all files inside the same package.
//
// Lowercase name means it is unexported.
// Other packages cannot access it directly.
var packageName = "Wallet Management Package"

// Wallet represents a user's wallet information.
//
// Capital W means Wallet is exported.
// Other packages can use wallet.Wallet.
type Wallet struct {

	// Exported fields.
	// Other packages can access these fields.
	Owner   string
	Balance float64
	Active  bool

	// Unexported field.
	// Only code inside package wallet can access it.
	internalID int
}

// NewWallet creates a new Wallet.
//
// This is a constructor-like function.
// Go does not have traditional class constructors.
//
// Exported function because its name starts with capital N.
//
// Another package can call:
// wallet.NewWallet("Huzaifa")
func NewWallet(owner string) Wallet {

	return Wallet{
		Owner:      owner,
		Balance:    0,
		Active:     true,
		internalID: 101,
	}
}

// Deposit adds money to the wallet.
//
// Pointer receiver:
// *Wallet allows us to modify the original Wallet.
//
// Exported method because D starts with capital letter.
func (w *Wallet) Deposit(amount float64) error {

	if amount <= 0 {
		return errors.New("deposit amount must be greater than zero")
	}

	if !w.Active {
		return errors.New("wallet is inactive")
	}

	w.Balance += amount

	return nil
}

// Withdraw removes money from the wallet.
//
// This is also an exported method.
func (w *Wallet) Withdraw(amount float64) error {

	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than zero")
	}

	if !w.Active {
		return errors.New("wallet is inactive")
	}

	if amount > w.Balance {
		return errors.New("insufficient wallet balance")
	}

	w.Balance -= amount

	return nil
}

// GetBalance returns the current wallet balance.
//
// Value receiver:
// This method only reads the balance.
// It does not modify the original Wallet.
func (w Wallet) GetBalance() float64 {

	return w.Balance
}

// getInternalID is an unexported function.
//
// It can only be called by code inside package wallet.
// Even another file in the same package can call it.
func getInternalID() int {

	return 101
}

// getOwner is an unexported method.
//
// It can only be accessed inside package wallet.
func (w Wallet) getOwner() string {

	return w.Owner
}

// GetWalletInformation is an exported method.
//
// It internally calls unexported methods and functions.
// This is allowed because all belong to the same package.
func (w Wallet) GetWalletInformation() string {

	return "Owner: " + w.getOwner()
}

// GetInternalID is an exported function.
//
// It uses an unexported function internally.
// Other packages can call GetInternalID(), but cannot call
// getInternalID() directly.
func GetInternalID() int {

	return getInternalID()
}

// GetPackageName returns the package-level variable.
//
// This function exposes package information safely.
func GetPackageName() string {

	return packageName
}

// GetWalletID returns the unexported ID of the wallet.
//
// Another package cannot access w.internalID directly,
// but it can obtain the value through this exported method.
func (w Wallet) GetWalletID() int {

	return w.internalID
}
