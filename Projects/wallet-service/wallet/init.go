package wallet

import "fmt"

// ============================================================================
// PHASE 2: PACKAGES, MODULES & PROJECT STRUCTURE
// TOPIC: PACKAGE INITIALIZATION
// FILE: wallet/init.go
// ============================================================================

// packageStatus is a package-level variable.
//
// It belongs to the wallet package.
// It can be accessed by other files inside the same package.
//
// Lowercase name means it is unexported.
// Other packages cannot access it directly.
var packageStatus = "Wallet package initialized"

// init() is a special function in Go.
//
// IMPORTANT:
// 1. Go automatically executes init() during package initialization.
// 2. We do not call init() manually.
// 3. It executes before the main() function.
// 4. It is useful for package-level initialization.
//
// C# comparison:
// Conceptually related to static initialization,
// but Go's initialization rules are different.
func init() {

	fmt.Println("[INIT] Wallet package is initializing...")

	// Update the package-level variable.
	packageStatus = "Wallet package is ready"
}

// GetPackageStatus is an exported function.
//
// Other packages can call this function to read packageStatus.
// The variable itself remains unexported.
func GetPackageStatus() string {

	return packageStatus
}
