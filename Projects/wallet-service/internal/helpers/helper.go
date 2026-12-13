package helpers

import "fmt"

// ============================================================================
// PHASE 2: PACKAGES, MODULES & PROJECT STRUCTURE
// TOPIC: INTERNAL PACKAGE
// FILE: internal/helpers/helper.go
// ============================================================================

// FormatOwner formats the wallet owner's name.
//
// Capital F means this function is exported from the helpers package.
//
// However, the internal directory rule restricts which packages
// are allowed to import this package.
//
// This function can be used by other packages inside the permitted
// parent directory tree.
func FormatOwner(owner string) string {

	return "Wallet Owner: " + owner
}

// FormatCurrency formats a numeric amount with a currency label.
//
// This is another exported function.
func FormatCurrency(amount float64, currency string) string {

	return currency + " " + FormatAmount(amount)
}

// FormatAmount is an unexported helper function.
//
// Lowercase F means it can only be accessed inside package helpers.
//
// FormatCurrency can call it because both functions belong
// to the same package.
func FormatAmount(amount float64) string {

	return formatNumber(amount)
}

// formatNumber is also unexported.
//
// It demonstrates that internal package functions can call
// other unexported functions within the same package.
func formatNumber(amount float64) string {

	return FormatFloat(amount)
}

// FormatFloat is exported within this package.
//
// This example keeps the formatting implementation simple.
func FormatFloat(amount float64) string {

	return fmt.Sprintf("%.2f", amount)
}
