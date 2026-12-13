package main

import (
	// ============================================================================
	// STANDARD LIBRARY PACKAGES
	// ============================================================================

	"errors"  // Used for creating and handling error values.
	"fmt"     // Used for formatted input and output.
	"strings" // Used for string manipulation operations.

	// ============================================================================
	// CUSTOM PACKAGE IMPORTS
	// ============================================================================

	// Importing our internal helpers package.
	// This package contains reusable helper functions.
	"wallet-service/internal/helpers"
	"wallet-service/wallet"

	// ============================================================================
	// IMPORT ALIAS - PHASE 2
	// ============================================================================

	// walletpkg is an alias for the wallet package.
	//
	// Normally, we import it like this:
	// "wallet-service/wallet"
	//
	// With an alias, we can access its exported identifiers using:
	// walletpkg.NewWallet()
	// walletpkg.NewProfile()
	//
	// C# comparison:
	// Conceptually similar to a using alias:
	// using walletpkg = SomeNamespace.Wallet;
	//
	// IMPORTANT:
	// Throughout main.go, replace wallet. with walletpkg.
	// when using this alias.
	walletpkg "wallet-service/wallet"
)

// ============================================================
// PHASE 1: GO PROGRAMMING FUNDAMENTALS
// Project: Wallet Service
// ============================================================

// ------------------------------------------------------------
// 1. STRUCTS
//
// Go Perspective:
// A struct is a custom data type used to group related fields
// (properties/data) together.
//
// C# Perspective:
// A Go struct is similar to a C# class when we talk about
// grouping properties or data members.
//
// Important Difference:
// Go does not have traditional classes.
// Structs are used to store data, while methods are defined
// separately and associated with the struct.
//
// C# Example:
//
// public class Wallet
// {
//     public string Owner { get; set; }
//     public decimal Balance { get; set; }
//     public bool Active { get; set; }
// }
//
// Go Example:
// ------------------------------------------------------------

//type Wallet struct {
//	Owner   string
//	Balance float64
//	Active  bool
//}

// ------------------------------------------------------------
// 2. METHODS
//
// Go Perspective:
// A method is a function associated with a specific type.
//
// In Go, methods are declared outside the struct and are
// associated with that struct using a Receiver.
//
// C# Perspective:
// In C#, methods are generally declared inside a class.
// In Go, methods are declared separately using receivers.
//
// C# Example:
//
// public class Wallet
// {
//     public decimal Balance { get; set; }
//
//     public void Deposit(decimal amount)
//     {
//         Balance += amount;
//     }
// }
//
// ------------------------------------------------------------

// ------------------------------------------------------------
// POINTER RECEIVER: (w *Wallet)
//
// Receiver:
// A receiver connects a method with a particular type.
//
// w:
// Receiver variable name. It can also be named wallet.
//
// *Wallet:
// Means that the receiver is a pointer to the Wallet type.
//
// A pointer holds the memory address of a value.
// It allows the method to access and modify the original Wallet.
//
// C# Perspective:
// Conceptually similar to modifying the same object through
// a reference, although Go pointers and C# references differ.
//
// VALUE RECEIVER vs POINTER RECEIVER:
//
// (w Wallet)  = Receives a copy of the Wallet struct.
// (w *Wallet) = Receives a pointer to the original Wallet.
//
// Important:
// Use a pointer receiver when you want to modify the original
// struct instead of working with a copy.
// ------------------------------------------------------------

// ------------------------------------------------------------
// DEPOSIT METHOD
//
// Deposit:
// Name of the method.
//
// amount float64:
// Parameter named amount with float64 data type.
//
// error:
// Return type of the method.
//
// The method returns an error if the deposit operation fails.
// If the operation succeeds, it returns nil.
//
// C# Perspective:
// Similar in purpose to returning an error/result from a method.
// However, Go uses explicit error values instead of throwing
// exceptions for ordinary error handling.
// ------------------------------------------------------------

func (w *Wallet) Deposit(amount float64) error {

	// --------------------------------------------------------
	// STEP 1: VALIDATION
	//
	// Check whether the deposit amount is zero or negative.
	//
	// <= means less than or equal to.
	//
	// Example:
	// amount = 0     -> Invalid
	// amount = -500  -> Invalid
	// amount = 2000  -> Valid
	//
	// --------------------------------------------------------

	if amount <= 0 {

		// errors.New() creates a new error value.
		//
		// This error is returned to the function caller.
		//
		// C# Comparison:
		// throw new Exception("Invalid deposit amount");
		//
		// Important:
		// Go returns an error value; it does not throw
		// an exception here.
		return errors.New("deposit amount must be greater than zero")
	}

	// --------------------------------------------------------
	// STEP 2: UPDATE WALLET BALANCE
	//
	// w.Balance:
	// Accesses the Balance field of the Wallet through
	// the pointer receiver.
	//
	// +=:
	// Adds the new deposit amount to the existing balance.
	//
	// Example:
	// Existing Balance = 5000
	// Deposit Amount   = 2000
	// Updated Balance  = 7000
	//
	// Because we are using *Wallet (Pointer Receiver),
	// the original Wallet balance gets updated.
	// --------------------------------------------------------

	w.Balance += amount

	// --------------------------------------------------------
	// STEP 3: SUCCESSFUL OPERATION
	//
	// nil means that no error occurred.
	//
	// The deposit operation has completed successfully.
	//
	// The caller can check the returned error:
	//
	// if err != nil {
	//     fmt.Println("Error:", err)
	// }
	// --------------------------------------------------------

	return nil
}

// ------------------------------------------------------------
// 3. WITHDRAW METHOD
//
// Go Perspective:
// Withdraw is a method associated with the Wallet struct.
// It is used to deduct money from the wallet balance.
//
// C# Perspective:
// In C#, we would normally define the Withdraw method
// inside the Wallet class.
//
// Example:
//
// public class Wallet
// {
//     public decimal Balance { get; set; }
//
//     public void Withdraw(decimal amount)
//     {
//         Balance -= amount;
//     }
// }
//
// In Go, we define the method outside the struct and
// associate it with Wallet using a Receiver.
// ------------------------------------------------------------

// ------------------------------------------------------------
// POINTER RECEIVER: (w *Wallet)
//
// Receiver:
// Connects this method with the Wallet type.
//
// w:
// Receiver variable name used to access Wallet fields.
//
// *Wallet:
// Means that w is a pointer to the original Wallet struct.
//
// A pointer holds the memory address of a value.
// It allows this method to modify the original Wallet balance.
//
// C# Perspective:
// Conceptually similar to modifying the same object through
// a reference, but Go pointers and C# references are different.
//
// Important:
// We use a Pointer Receiver because Withdraw needs to
// modify the original Wallet balance.
// ------------------------------------------------------------

// ------------------------------------------------------------
// WITHDRAW METHOD DECLARATION
//
// Withdraw:
// Method name.
//
// amount float64:
// Parameter that receives the withdrawal amount.
//
// error:
// Return type of the method.
//
// The method returns an error if the withdrawal operation
// cannot be completed.
//
// If the withdrawal is successful, it returns nil.
// ------------------------------------------------------------

func (w *Wallet) Withdraw(amount float64) error {

	// --------------------------------------------------------
	// STEP 1: VALIDATE WITHDRAWAL AMOUNT
	//
	// Check whether the withdrawal amount is zero or negative.
	//
	// <= means less than or equal to.
	//
	// Examples:
	// amount = 0      -> Invalid withdrawal
	// amount = -500   -> Invalid withdrawal
	// amount = 2000   -> Valid amount (subject to balance check)
	// --------------------------------------------------------

	if amount <= 0 {

		// errors.New() creates a new error value.
		//
		// We return this error to the caller because
		// zero or negative withdrawal amounts are invalid.
		//
		// C# Comparison:
		// throw new Exception("Invalid withdrawal amount");
		//
		// Important:
		// Go returns an error value instead of throwing
		// an exception for this ordinary validation failure.

		return errors.New("withdrawal amount must be greater than zero")
	}

	// --------------------------------------------------------
	// STEP 2: CHECK SUFFICIENT WALLET BALANCE
	//
	// Compare the requested withdrawal amount with
	// the wallet's current balance.
	//
	// > means greater than.
	//
	// If the requested amount is greater than the available
	// balance, the withdrawal must not be allowed.
	//
	// Example:
	// Wallet Balance       = 5000
	// Withdrawal Amount   = 7000
	//
	// 7000 > 5000 = true
	//
	// Therefore, the withdrawal will be rejected.
	// --------------------------------------------------------

	if amount > w.Balance {

		// Return an error because the wallet does not
		// have enough money to complete the withdrawal.
		//
		// This prevents the wallet balance from becoming
		// negative through this operation.

		return errors.New("insufficient wallet balance")
	}

	// --------------------------------------------------------
	// STEP 3: DEDUCT WITHDRAWAL AMOUNT
	//
	// w.Balance:
	// Accesses the Balance field of the original Wallet.
	//
	// -=:
	// Subtracts the withdrawal amount from the existing balance.
	//
	// Example:
	// Existing Balance      = 5000
	// Withdrawal Amount     = 2000
	// Remaining Balance     = 3000
	//
	// Because we use a Pointer Receiver (*Wallet),
	// the original Wallet balance gets updated.
	// --------------------------------------------------------

	w.Balance -= amount

	// --------------------------------------------------------
	// STEP 4: SUCCESSFUL WITHDRAWAL
	//
	// nil means no error occurred.
	//
	// The withdrawal operation completed successfully.
	//
	// The caller can check the returned error using:
	//
	// if err != nil {
	//     fmt.Println("Withdrawal Failed:", err)
	// }
	// --------------------------------------------------------

	return nil
}

// ------------------------------------------------------------
// 3. INTERFACES
//
// Go Perspective:
// An interface defines a set of method signatures.
// It specifies WHAT methods a type must provide,
// but does not define HOW those methods work.
//
// Any type that provides all the methods defined in an
// interface automatically satisfies that interface.
//
// C# Perspective:
// An interface in Go is conceptually similar to an
// interface in C# / .NET.
//
// C# Example:
//
// public interface IWalletOperations
// {
//     void Deposit(decimal amount);
//     void Withdraw(decimal amount);
// }
//
// In C#, a class explicitly declares that it implements
// an interface:
//
// public class Wallet : IWalletOperations
//
// Important Difference:
// In Go, we do not need to explicitly declare
// "implements" or ": WalletOperations".
//
// If a type has all the required methods with matching
// signatures, it automatically satisfies the interface.
// ------------------------------------------------------------

// ------------------------------------------------------------
// INTERFACE DECLARATION
//
// type:
// Keyword used to declare a new custom type.
//
// WalletOperations:
// Name of our interface.
//
// interface:
// Keyword used to define an interface in Go.
//
// This interface defines the operations that a Wallet
// implementation must provide.
//
// The interface acts as a CONTRACT between the code
// that uses these operations and the type that provides them.
//
// C# Perspective:
// Similar to declaring an interface such as
// IWalletOperations in a .NET application.
// ------------------------------------------------------------

type WalletOperations interface {

	// --------------------------------------------------------
	// 1. DEPOSIT METHOD SIGNATURE
	//
	// Deposit:
	//    Name of the required method.
	//
	//    amount float64:
	//    Accepts a parameter named amount of type float64.
	//
	//    error:
	//    Specifies that the method must return an error value.
	//
	//    Important:
	//    This is only a method signature.
	//    We are NOT writing the actual Deposit business logic here.
	//
	//    The actual implementation is provided by the Wallet type.
	//
	//    C# Comparison:
	//    void Deposit(decimal amount);
	//    --------------------------------------------------------

	Deposit(amount float64) error

	// --------------------------------------------------------
	// 2. WITHDRAW METHOD SIGNATURE
	//
	// Withdraw:
	//    Name of the required method.
	//
	//    amount float64:
	//    Accepts a parameter named amount of type float64.
	//
	//    error:
	//    Specifies that the method must return an error value.
	//
	//    Important:
	//    This is also only a method signature.
	//    The actual withdrawal logic is defined separately.
	//
	//    Any type satisfying this interface must provide
	//    both Deposit() and Withdraw() methods.
	//
	//    C# Comparison:
	//    void Withdraw(decimal amount);
	//    --------------------------------------------------------

	Withdraw(amount float64) error
}

// ------------------------------------------------------------
// IMPLICIT INTERFACE IMPLEMENTATION
//
// In Go, a type automatically satisfies an interface when
// it provides all the methods required by that interface.
//
// Our Wallet type already has:
//
// 1. Deposit(amount float64) error
// 2. Withdraw(amount float64) error
//
// Both methods use the *Wallet pointer receiver.
//
// Therefore, *Wallet automatically satisfies
// the WalletOperations interface.
//
// Unlike C#, we do not need to write:
//
// type Wallet struct implements WalletOperations
//
// Go checks whether the required methods are available.
// ------------------------------------------------------------

// ------------------------------------------------------------
// INTERFACE USAGE
//
// We can declare a variable using the interface type:
//
// var operations WalletOperations
//
// Then assign a value whose type satisfies the interface:
//
// operations = &myWallet
//
// Now we can call Deposit() and Withdraw() through
// the interface variable.
//
// This allows us to write code that depends on an interface
// instead of depending directly on a concrete implementation.
// ------------------------------------------------------------

// ------------------------------------------------------------
// INTERFACE vs REPOSITORY PATTERN
//
// Important Difference:
//
// An interface is a Go language feature.
// Repository Pattern is a software design pattern.
//
// An interface can be used to implement the Repository Pattern,
// but every interface is NOT a repository.
//
// Example of a repository interface:
type WalletRepository interface {
	GetByID(id int) (*Wallet, error)
	Update(wallet *Wallet) error
}

//
// This repository interface can abstract database operations.
//
// In our Wallet Service, WalletOperations represents
// wallet business operations, not database operations.
// ------------------------------------------------------------

// ------------------------------------------------------------
// 4. FUNCTIONS
// Functions are reusable blocks of code.
// This function returns a formatted wallet summary.
// ------------------------------------------------------------

func GetWalletSummary(owner string, balance float64) string {

	return fmt.Sprintf(
		"Owner: %s | Balance: %.2f",
		owner,
		balance,
	)
}

// ------------------------------------------------------------
// 5. MULTIPLE RETURN VALUES
// Go functions can return multiple values.
// Here we return a result and an error.
// ------------------------------------------------------------

func CalculateBonus(balance float64) (float64, error) {

	if balance < 0 {
		return 0, errors.New("balance cannot be negative")
	}

	bonus := balance * 0.05

	return bonus, nil
}

// ------------------------------------------------------------
// 6. MAIN FUNCTION
// Execution of this program starts here.
// ------------------------------------------------------------

func main() {

	// ============================================================================
	//                         PHASE 1 START
	//                    GO PROGRAMMING FUNDAMENTALS
	// ============================================================================
	//
	// Topics Covered:
	// 1. Variables and Constants
	// 2. Data Types and Zero Values
	// 3. Type Conversion and Operators
	// 4. Conditional Statements and Loops
	// 5. Arrays, Slices and Maps
	// 6. Functions and Multiple Return Values
	// 7. Pointers
	// 8. Structs and Methods
	// 9. Interfaces
	// 10. Error Handling
	// 11. Defer and Strings
	//
	// ============================================================================
	fmt.Println("====================================")
	fmt.Println("       GO WALLET SERVICE")
	fmt.Println("====================================")

	// --------------------------------------------------------
	// 7. VARIABLES
	// Variables store data that can change during execution.
	// --------------------------------------------------------

	var owner string = "Huzaifa"

	// Type inference: Go automatically detects the data type.
	var age = 25

	// Short declaration operator (:=).
	// This syntax is available inside functions.
	currency := "PKR"

	fmt.Println("\n--- VARIABLES ---")
	fmt.Println("Owner:", owner)
	fmt.Println("Age:", age)
	fmt.Println("Currency:", currency)

	// --------------------------------------------------------
	// 8. CONSTANTS
	// Constants store values that cannot be reassigned.
	// --------------------------------------------------------

	const appName = "Wallet Service"
	const version = 1.0

	fmt.Println("\n--- CONSTANTS ---")
	fmt.Println("Application:", appName)
	fmt.Println("Version:", version)

	// --------------------------------------------------------
	// 9. DATA TYPES AND ZERO VALUES
	// Go is statically typed.
	// Every variable has a specific data type.
	//
	// Zero values:
	// int     = 0
	// float64 = 0
	// string  = ""
	// bool    = false
	// --------------------------------------------------------

	var accountNumber int
	var balance float64
	var username string
	var isActive bool

	fmt.Println("\n--- ZERO VALUES ---")
	fmt.Println(accountNumber, balance, username, isActive)

	// Different basic data types.
	var walletID int64 = 1001
	var interestRate float64 = 5.5
	var message string = "Welcome!"
	var verified bool = true

	fmt.Println("\n--- DATA TYPES ---")
	fmt.Println(walletID, interestRate, message, verified)

	// --------------------------------------------------------
	// 10. TYPE CONVERSION
	// Go requires explicit conversion between numeric types.
	// --------------------------------------------------------

	var wholeNumber int = 100

	convertedNumber := float64(wholeNumber)

	fmt.Println("\n--- TYPE CONVERSION ---")
	fmt.Println("Original:", wholeNumber)
	fmt.Println("Converted:", convertedNumber)

	// --------------------------------------------------------
	// 11. OPERATORS
	// Arithmetic, comparison and logical operators.
	// --------------------------------------------------------

	a := 100
	b := 50

	fmt.Println("\n--- OPERATORS ---")
	fmt.Println("Addition:", a+b)
	fmt.Println("Subtraction:", a-b)
	fmt.Println("Multiplication:", a*b)
	fmt.Println("Division:", a/b)
	fmt.Println("Remainder:", a%b)

	fmt.Println("Is a greater than b?", a > b)
	fmt.Println("Are both positive?", a > 0 && b > 0)

	// --------------------------------------------------------
	// 12. CONDITIONAL STATEMENTS
	// if / else is used for decision making.
	// --------------------------------------------------------

	fmt.Println("\n--- CONDITIONS ---")

	if balance >= 1000 {
		fmt.Println("Premium wallet")
	} else {
		fmt.Println("Standard wallet")
	}

	// Switch selects a matching case.
	status := "active"

	switch status {
	case "active":
		fmt.Println("Wallet is active")
	case "blocked":
		fmt.Println("Wallet is blocked")
	default:
		fmt.Println("Unknown wallet status")
	}

	// --------------------------------------------------------
	// 13. LOOPS
	// Go uses the for keyword for different loop patterns.
	// --------------------------------------------------------

	fmt.Println("\n--- FOR LOOP ---")

	for i := 1; i <= 5; i++ {
		fmt.Println("Transaction number:", i)
	}

	// Range iterates over collections.
	// --------------------------------------------------------

	// --------------------------------------------------------
	// 14. ARRAYS
	// Arrays have a fixed size.
	// --------------------------------------------------------

	var transactionIDs [3]int = [3]int{101, 102, 103}

	fmt.Println("\n--- ARRAYS ---")

	for index, id := range transactionIDs {
		fmt.Println("Index:", index, "Transaction ID:", id)
	}

	// --------------------------------------------------------
	// 15. SLICES
	// Slices are flexible, dynamically sized views over arrays.
	// --------------------------------------------------------

	transactions := []string{
		"Deposit",
		"Withdrawal",
		"Transfer",
	}

	transactions = append(transactions, "Refund")

	fmt.Println("\n--- SLICES ---")

	for _, transaction := range transactions {
		fmt.Println(transaction)
	}

	// --------------------------------------------------------
	// 16. MAPS
	// Maps store data in key-value pairs.
	// Similar to Dictionary in C#.
	// --------------------------------------------------------

	wallets := map[string]float64{
		"Huzaifa":  5000,
		"Ahmed":    3000,
		"Muhammad": 7000,
	}

	fmt.Println("\n--- MAPS ---")

	for name, amount := range wallets {
		fmt.Println(name, amount)
	}

	// Access a particular map value.
	fmt.Println("Huzaifa's balance:", wallets["Huzaifa"])

	// --------------------------------------------------------
	// 17. FUNCTIONS AND MULTIPLE RETURN VALUES
	// --------------------------------------------------------

	fmt.Println("\n--- FUNCTIONS ---")

	summary := GetWalletSummary("Huzaifa", 5000)
	fmt.Println(summary)

	bonus, err := CalculateBonus(5000)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Bonus:", bonus)
	}

	// --------------------------------------------------------
	// 18. POINTERS
	// A pointer stores the memory address of a variable.
	// & gets an address; * dereferences a pointer.
	// --------------------------------------------------------

	number := 100

	pointer := &number

	fmt.Println("\n--- POINTERS ---")
	fmt.Println("Original value:", number)
	fmt.Println("Memory address:", pointer)
	fmt.Println("Value through pointer:", *pointer)

	*pointer = 200

	fmt.Println("Updated value:", number)

	// --------------------------------------------------------
	// 19. STRUCTS AND METHODS
	// Creating a Wallet object using our custom struct.
	// --------------------------------------------------------

	fmt.Println("\n--- STRUCTS AND METHODS ---")

	myWallet := Wallet{
		Owner:   "Huzaifa",
		Balance: 5000,
		Active:  true,
	}

	fmt.Println("Owner:", myWallet.Owner)
	fmt.Println("Balance:", myWallet.Balance)

	// Calling Deposit method.
	err = myWallet.Deposit(1000)

	if err != nil {
		fmt.Println("Deposit error:", err)
	} else {
		fmt.Println("Deposit successful")
	}

	// Calling Withdraw method.
	err = myWallet.Withdraw(500)

	if err != nil {
		fmt.Println("Withdrawal error:", err)
	} else {
		fmt.Println("Withdrawal successful")
	}

	fmt.Println("Updated balance:", myWallet.Balance)

	// --------------------------------------------------------
	// 20. INTERFACES
	// Wallet implements WalletOperations because it has
	// both required methods: Deposit and Withdraw.
	// --------------------------------------------------------

	fmt.Println("\n--- INTERFACES ---")

	var operations WalletOperations = &myWallet

	err = operations.Deposit(250)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Interface deposit successful")
	}

	// --------------------------------------------------------
	// 21. ERROR HANDLING
	// Go commonly uses explicit error return values.
	// nil means there is no error.
	// --------------------------------------------------------

	fmt.Println("\n--- ERROR HANDLING ---")

	err = myWallet.Withdraw(100000)

	if err != nil {
		fmt.Println("Transaction failed:", err)
	} else {
		fmt.Println("Transaction successful")
	}

	// --------------------------------------------------------
	// 22. DEFER
	// Deferred functions execute when the surrounding
	// function is about to return.
	// --------------------------------------------------------

	defer fmt.Println("\nWallet Service program finished.")

	fmt.Println("\n--- STRING PACKAGE ---")

	// strings.ToUpper converts text to uppercase.
	fmt.Println(strings.ToUpper("go programming"))

	fmt.Println("\n====================================")
	fmt.Println("       PHASE 1 PRACTICE COMPLETE")
	fmt.Println("====================================")
	// ============================================================================
	//                          PHASE 1 END
	// ============================================================================

	// ============================================================================
	//                          PHASE 2 START
	//             PACKAGES, MODULES & PROJECT STRUCTURE
	// ============================================================================
	//
	// Topics Covered:
	// 1. Custom Packages
	// 2. Multiple Files in Same Package
	// 3. Exported vs Unexported Identifiers
	// 4. Package Initialization (init)
	// 5. Internal Packages
	// 6. Wallet Package Integration
	// 7. Package Imports and Usage
	//
	// ============================================================================
	// ============================================================================
	// PHASE 2 - SECTION 1
	// CUSTOM PACKAGE: PROFILE
	// FILE: wallet/profile.go
	// ============================================================================

	// Using the Profile struct from wallet package.
	// Profile package
	userProfile := walletpkg.NewProfile("Huzaifa", "Karachi")

	fmt.Println("\n--- SEPARATE PACKAGE DEMO ---")
	fmt.Println("Owner:", userProfile.Owner)
	fmt.Println("City:", userProfile.City)
	fmt.Println("Active:", userProfile.Active)
	// ============================================================================
	// PHASE 2 - SECTION 2
	// EXPORTED VS UNEXPORTED IDENTIFIERS
	// FILE: wallet/profile.go AND wallet/wallet.go
	// ============================================================================

	fmt.Println("\n--- PHASE 2: EXPORTED VS UNEXPORTED ---")

	userProfile.DisplayProfile()

	fmt.Println("\n--- PROFILE INFORMATION ---")
	walletpkg.GetProfileInformation()
	// ============================================================================
	// PHASE 2 - SECTION 3
	// INTERNAL PACKAGE IMPLEMENTATION
	// FILE: internal/helpers/helper.go
	// ============================================================================

	fmt.Println("\n--- INTERNAL HELPERS PACKAGE ---")

	// Calling FormatOwner() from internal/helpers package.
	formattedOwner := helpers.FormatOwner("Huzaifa")

	fmt.Println(formattedOwner)

	// Calling FormatCurrency() from internal/helpers package.
	formattedCurrency := helpers.FormatCurrency(5000, "PKR")

	fmt.Println(formattedCurrency)

	// ============================================================================
	// PHASE 2 - SECTION 4
	// WALLET PACKAGE OPERATIONS
	// FILE: wallet/wallet.go
	// ============================================================================

	// Yahan NewWallet(), Deposit(), Withdraw()
	// aur baqi Wallet package methods ka code rahega.

	fmt.Println("\n====================================")
	fmt.Println("    PHASE 2: WALLET INTEGRATION")
	fmt.Println("====================================")

	// ------------------------------------------------------------------------
	// 1. CREATE WALLET USING CUSTOM PACKAGE
	// ------------------------------------------------------------------------

	// NewWallet() is an exported function from package wallet.
	//
	// It creates a new Wallet and returns its value.
	//
	// C# comparison:
	// Similar purpose to creating an object using a constructor.
	//
	// IMPORTANT:
	// This Wallet belongs to package wallet.
	// It is different from the root package main Wallet used in Phase 1.

	userWallet := wallet.NewWallet("Huzaifa")

	fmt.Println("\n--- WALLET INFORMATION ---")

	// Access exported fields from another package.
	fmt.Println("Owner:", userWallet.Owner)
	fmt.Println("Initial Balance:", userWallet.GetBalance())
	fmt.Println("Wallet Active:", userWallet.Active)

	// ------------------------------------------------------------------------
	// 2. DEPOSIT OPERATION
	// ------------------------------------------------------------------------

	fmt.Println("\n--- DEPOSIT OPERATION ---")

	// Deposit() is an exported method.
	// Its pointer receiver modifies the original wallet balance.

	err = userWallet.Deposit(5000)

	if err != nil {
		fmt.Println("Deposit Error:", err)
	} else {
		fmt.Println("Deposit Successful")
	}

	fmt.Println("Balance After Deposit:", userWallet.GetBalance())

	// ------------------------------------------------------------------------
	// 3. WITHDRAWAL OPERATION
	// ------------------------------------------------------------------------

	fmt.Println("\n--- WITHDRAWAL OPERATION ---")

	err = userWallet.Withdraw(1500)

	if err != nil {
		fmt.Println("Withdrawal Error:", err)
	} else {
		fmt.Println("Withdrawal Successful")
	}

	fmt.Println("Balance After Withdrawal:", userWallet.GetBalance())

	// ------------------------------------------------------------------------
	// 4. EXPORTED METHOD CALLING UNEXPORTED METHOD
	// ------------------------------------------------------------------------

	fmt.Println("\n--- WALLET INFORMATION ---")

	// GetWalletInformation() is exported.
	// Internally, it calls the unexported getOwner() method.
	//
	// Another package can call the exported method,
	// but cannot directly call getOwner().

	fmt.Println(userWallet.GetWalletInformation())

	// ------------------------------------------------------------------------
	// 5. ACCESS UNEXPORTED FIELD THROUGH EXPORTED METHOD
	// ------------------------------------------------------------------------

	// internalID is unexported.
	// We cannot access userWallet.internalID directly from main.
	//
	// GetWalletID() is exported and safely returns its value.

	fmt.Println("Wallet Internal ID:", userWallet.GetWalletID())

	// ------------------------------------------------------------------------
	// 6. ACCESS PACKAGE-LEVEL INFORMATION
	// ------------------------------------------------------------------------

	// GetPackageName() is exported.
	// It returns the unexported packageName variable.

	fmt.Println("Package Name:", wallet.GetPackageName())

	// GetInternalID() is exported.
	// Internally, it calls the unexported getInternalID() function.

	fmt.Println("Internal ID:", wallet.GetInternalID())

	// ============================================================================
	// PHASE 2 - SECTION 5
	// PACKAGE INITIALIZATION
	// FILE: wallet/init.go
	// ============================================================================

	// GetPackageStatus() comes from wallet/init.go.
	//
	// The init() function already executed automatically
	// before main() started.

	fmt.Println("Package Status:", walletpkg.GetPackageStatus())

	fmt.Println("\n====================================")
	fmt.Println("    PHASE 2 INTEGRATION COMPLETE")
	fmt.Println("====================================")
	// ============================================================================
	//                          PHASE 2 END
	// ============================================================================

}
