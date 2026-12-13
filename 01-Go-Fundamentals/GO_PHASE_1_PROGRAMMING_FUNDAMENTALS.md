# Go Learning Roadmap --- Phase 1

## Go Programming Fundamentals

### Project: Wallet Service

**Language:** Go (Golang)\
**Learning approach:** Go concepts with C# / .NET comparisons\
**Status:** Phase 1 learning reference and revision guide

------------------------------------------------------------------------

# 1. Phase 1 ka maqsad

Phase 1 mein humne Go programming language ke fundamentals seekhe aur
unhein ek simple Wallet Service example ke saath practice kiya.

Is phase ka objective tha:

-   Go syntax aur basic data types samajhna.
-   Conditions, loops aur collections use karna.
-   Functions aur multiple return values samajhna.
-   Pointers, structs aur methods ka use karna.
-   Interfaces aur Go ke implicit interface implementation ko samajhna.
-   Explicit error handling aur `defer` ka basic concept seekhna.
-   Go standard library ke `fmt` aur `strings` packages ka introduction
    lena.

**Important:** Phase 1 ka code ek learning/demo program hai. Yeh
production-ready wallet ya banking implementation nahi hai.

------------------------------------------------------------------------

# 2. Phase 1 project structure

Phase 1 mein humne fundamentals ko ek main Go file mein practice kiya.

``` text
wallet-service/
│
├── main.go                 # Phase 1 fundamentals and examples
├── wallet.go               # Wallet struct, methods and interface
├── go.mod                  # Go module definition
├── phase1-backup.txt       # Backup of the Phase 1 main.go
├── GO_COMMANDS_NOTES.md    # Go command reference
│
└── Golang Documentation/
    ├── PHASE-1-GO-FUNDAMENTALS.md
    └── PHASE-2-PACKAGES-MODULES.md
```

The exact files in the local project may evolve as the learning project
grows. The important point is that Phase 1 examples were first explored
in a simple program before being organized into separate packages in
Phase 2.

------------------------------------------------------------------------

# 3. Go program structure

A Go source file begins with a package declaration.

``` go
package main
```

-   `package` is a Go keyword.
-   `main` is the package name used for an executable program.
-   An executable program starts running from `func main()`.

The Phase 1 program imported standard library packages:

``` go
import (
    "errors"
    "fmt"
    "strings"
)
```

-   `errors` provides functions for creating error values.
-   `fmt` provides formatted input and output.
-   `strings` provides string manipulation functions.

### C# comparison

A Go `import` is conceptually similar to bringing namespaces/types into
use with C# `using`, but Go package imports and C# namespaces are not
identical.

------------------------------------------------------------------------

# 4. Variables

Variables store values that can change while a program runs.

## 4.1 Explicit type declaration

``` go
var owner string = "Huzaifa"
```

-   `var` declares a variable.
-   `owner` is the variable name.
-   `string` is its data type.
-   `"Huzaifa"` is its initial value.

C# comparison:

``` csharp
string owner = "Huzaifa";
```

## 4.2 Type inference

``` go
var age = 25
```

Go infers the type from the assigned value. Here, `age` becomes an
`int`.

C# also supports local variable type inference with `var`, although the
language rules differ.

## 4.3 Short variable declaration

``` go
currency := "PKR"
```

-   `:=` declares and initializes a variable.
-   Go infers its type.
-   Short declaration is used inside functions, not as a package-level
    declaration.

C# comparison:

``` csharp
var currency = "PKR";
```

------------------------------------------------------------------------

# 5. Constants

Constants represent values that cannot be reassigned.

``` go
const appName = "Wallet Service"
const version = 1.0
```

C# comparison:

``` csharp
const string AppName = "Wallet Service";
const double Version = 1.0;
```

Go constants are compile-time values and have their own typing rules.

------------------------------------------------------------------------

# 6. Data types and zero values

Go is statically typed. Each variable has a type.

Examples from the Wallet Service practice:

``` go
var walletID int64 = 1001
var interestRate float64 = 5.5
var message string = "Welcome!"
var verified bool = true
```

Common basic types:

  Go type     Purpose                 C# comparison
  ----------- ----------------------- ------------------------------
  `int`       Integer                 `int` (platform-sized in Go)
  `int64`     64-bit integer          `long`
  `float64`   64-bit floating-point   `double`
  `string`    Text                    `string`
  `bool`      True/false              `bool`

## 6.1 Zero values

When a variable is declared without an explicit initial value, Go
assigns its zero value.

  Go type                Zero value
  ---------------------- ------------
  Integer types          `0`
  Floating-point types   `0`
  `string`               `""`
  `bool`                 `false`

Example:

``` go
var accountNumber int
var balance float64
var username string
var isActive bool

fmt.Println(accountNumber, balance, username, isActive)
```

Expected values:

``` text
0 0  false
```

The empty string produces an empty space in the printed output.

------------------------------------------------------------------------

# 7. Type conversion

Go requires explicit conversion between different numeric types.

``` go
var wholeNumber int = 100

convertedNumber := float64(wholeNumber)

fmt.Println("Original:", wholeNumber)
fmt.Println("Converted:", convertedNumber)
```

C# comparison:

``` csharp
int wholeNumber = 100;
double convertedNumber = (double)wholeNumber;
```

Do not assume Go will automatically convert one numeric type into
another.

------------------------------------------------------------------------

# 8. Operators

Operators perform calculations and comparisons.

``` go
a := 100
b := 50

fmt.Println("Addition:", a+b)
fmt.Println("Subtraction:", a-b)
fmt.Println("Multiplication:", a*b)
fmt.Println("Division:", a/b)
fmt.Println("Remainder:", a%b)

fmt.Println("Is a greater than b?", a > b)
fmt.Println("Are both positive?", a > 0 && b > 0)
```

Common operator groups:

  Category     Operators
  ------------ ----------------------------------
  Arithmetic   `+`, `-`, `*`, `/`, `%`
  Comparison   `==`, `!=`, `>`, `<`, `>=`, `<=`
  Logical      `&&`, `||`, `!`
  Assignment   `=`, `+=`, `-=`, etc.

C# uses many of the same operator symbols.

------------------------------------------------------------------------

# 9. Conditional statements

Conditions allow a program to make decisions.

## 9.1 if / else

``` go
if balance >= 1000 {
    fmt.Println("Premium wallet")
} else {
    fmt.Println("Standard wallet")
}
```

Go does not require parentheses around the condition. Braces are
required.

C# comparison:

``` csharp
if (balance >= 1000)
{
    Console.WriteLine("Premium wallet");
}
else
{
    Console.WriteLine("Standard wallet");
}
```

## 9.2 switch

``` go
status := "active"

switch status {
case "active":
    fmt.Println("Wallet is active")
case "blocked":
    fmt.Println("Wallet is blocked")
default:
    fmt.Println("Unknown wallet status")
}
```

A `switch` selects a matching case. Go automatically stops after a
matched case unless explicit fallthrough behavior is used.

------------------------------------------------------------------------

# 10. Loops

Go uses the `for` keyword for its loop forms.

## 10.1 Traditional for loop

``` go
for i := 1; i <= 5; i++ {
    fmt.Println("Transaction number:", i)
}
```

This loop: 1. Initializes `i` to 1. 2. Checks whether `i <= 5`. 3. Runs
the body when the condition is true. 4. Increments `i`. 5. Stops when
the condition becomes false.

C# comparison:

``` csharp
for (int i = 1; i <= 5; i++)
{
    Console.WriteLine(i);
}
```

## 10.2 Range

The `range` keyword is used to iterate over arrays, slices, maps and
other supported data structures.

Examples appear in the Arrays, Slices and Maps sections below.

------------------------------------------------------------------------

# 11. Arrays

An array has a fixed length.

``` go
var transactionIDs [3]int = [3]int{101, 102, 103}

for index, id := range transactionIDs {
    fmt.Println("Index:", index, "Transaction ID:", id)
}
```

-   `[3]int` means an array of exactly three integers.
-   `range` provides the index and value.
-   The array length is part of its type.

C# comparison: an array such as `int[]` also has a fixed length after
creation, though Go includes the length in the array type itself.

------------------------------------------------------------------------

# 12. Slices

A slice is a flexible, dynamically sized view over an underlying array.

``` go
transactions := []string{
    "Deposit",
    "Withdrawal",
    "Transfer",
}

transactions = append(transactions, "Refund")

for _, transaction := range transactions {
    fmt.Println(transaction)
}
```

Important points:

-   `[]string` declares a slice of strings.
-   `append` adds an element and returns the resulting slice.
-   `_` is the blank identifier. Here it ignores the index returned by
    `range`.

C# comparison: a slice is often compared to a `List<T>` for its flexible
size, but a Go slice is not the same as a C# List. A slice is a
descriptor over an underlying array.

------------------------------------------------------------------------

# 13. Maps

Maps store key-value pairs.

``` go
wallets := map[string]float64{
    "Huzaifa":  5000,
    "Ahmed":    3000,
    "Muhammad": 7000,
}

for name, amount := range wallets {
    fmt.Println(name, amount)
}

fmt.Println("Huzaifa's balance:", wallets["Huzaifa"])
```

-   `map[string]float64` means keys are strings and values are float64.
-   Map values are accessed using their keys.
-   Map iteration order is not guaranteed.

C# comparison: a Go map is conceptually similar to
`Dictionary<TKey, TValue>`.

------------------------------------------------------------------------

# 14. Functions

Functions are reusable blocks of code.

``` go
func GetWalletSummary(owner string, balance float64) string {
    return fmt.Sprintf(
        "Owner: %s | Balance: %.2f",
        owner,
        balance,
    )
}
```

Breakdown:

-   `func` declares a function.
-   `GetWalletSummary` is the function name.
-   `owner string` and `balance float64` are parameters.
-   `string` after the parentheses is the return type.
-   `return` sends the result back to the caller.

Usage:

``` go
summary := GetWalletSummary("Huzaifa", 5000)
fmt.Println(summary)
```

C# comparison:

``` csharp
string GetWalletSummary(string owner, double balance)
{
    return $"Owner: {owner} | Balance: {balance:F2}";
}
```

------------------------------------------------------------------------

# 15. Multiple return values

Go functions can return more than one value.

``` go
func CalculateBonus(balance float64) (float64, error) {
    if balance < 0 {
        return 0, errors.New("balance cannot be negative")
    }

    bonus := balance * 0.05

    return bonus, nil
}
```

Usage:

``` go
bonus, err := CalculateBonus(5000)

if err != nil {
    fmt.Println("Error:", err)
} else {
    fmt.Println("Bonus:", bonus)
}
```

Important points:

-   `(float64, error)` declares two return values.
-   On failure, the function returns an error.
-   `nil` means no error.
-   The caller checks the error explicitly.

C# comparison: a method can return a tuple or a result object. Go
commonly uses an explicit value-plus-error return pattern.

------------------------------------------------------------------------

# 16. Pointers

A pointer stores the memory address of a value.

``` go
number := 100

pointer := &number

fmt.Println("Original value:", number)
fmt.Println("Memory address:", pointer)
fmt.Println("Value through pointer:", *pointer)

*pointer = 200

fmt.Println("Updated value:", number)
```

Key symbols:

  Symbol       Meaning
  ------------ ----------------------------------------------
  `&number`    Gets the address of `number`
  `*pointer`   Dereferences the pointer to access its value
  `*int`       A pointer to an integer

C# comparison: Go pointers are conceptually related to references, but
they are not the same as C# object references. Go explicitly exposes
pointer operations.

------------------------------------------------------------------------

# 17. Structs

A struct is a custom data type that groups related fields.

``` go
type Wallet struct {
    Owner   string
    Balance float64
    Active  bool
}
```

C# comparison:

``` csharp
public class Wallet
{
    public string Owner { get; set; }
    public decimal Balance { get; set; }
    public bool Active { get; set; }
}
```

Important difference:

-   Go does not have traditional classes.
-   Structs group data.
-   Methods are declared separately and associated with a type using
    receivers.

Create a value:

``` go
myWallet := Wallet{
    Owner:   "Huzaifa",
    Balance: 5000,
    Active:  true,
}
```

------------------------------------------------------------------------

# 18. Methods and receivers

A method is a function associated with a type.

In Go, methods are declared outside the struct and connected to the type
through a receiver.

## 18.1 Pointer receiver

``` go
func (w *Wallet) Deposit(amount float64) error {
    if amount <= 0 {
        return errors.New("deposit amount must be greater than zero")
    }

    w.Balance += amount
    return nil
}
```

Breakdown:

-   `func` declares the method.
-   `(w *Wallet)` is the receiver.
-   `w` is the receiver variable name.
-   `*Wallet` means the receiver is a pointer to Wallet.
-   `amount float64` is the parameter.
-   `error` is the return type.

A pointer receiver allows the method to modify the original Wallet
value.

## 18.2 Value receiver vs pointer receiver

``` go
func (w Wallet) GetBalance() float64 {
    return w.Balance
}
```

-   `(w Wallet)` receives a copy of the struct.
-   `(w *Wallet)` receives a pointer to the original struct.

Use a pointer receiver when the method needs to modify the original
value or when copying the struct is undesirable.

C# comparison: C# instance methods commonly modify the object's state.
Go makes the receiver choice explicit.

------------------------------------------------------------------------

# 19. Deposit method

``` go
func (w *Wallet) Deposit(amount float64) error {
    if amount <= 0 {
        return errors.New("deposit amount must be greater than zero")
    }

    w.Balance += amount

    return nil
}
```

Step-by-step:

1.  Validate the deposit amount.
2.  Reject zero or negative amounts.
3.  Add the amount to the existing balance.
4.  Return `nil` when the operation succeeds.

Example:

``` text
Existing balance = 5000
Deposit amount   = 2000
Updated balance  = 7000
```

The pointer receiver allows the original wallet balance to be updated.

C# comparison: validation and state update are similar to a method on a
Wallet class. However, Go returns an error value rather than throwing an
exception for this ordinary validation failure.

------------------------------------------------------------------------

# 20. Withdraw method

``` go
func (w *Wallet) Withdraw(amount float64) error {
    if amount <= 0 {
        return errors.New("withdrawal amount must be greater than zero")
    }

    if amount > w.Balance {
        return errors.New("insufficient wallet balance")
    }

    w.Balance -= amount

    return nil
}
```

Step-by-step:

1.  Validate that the amount is positive.
2.  Check that the wallet has enough balance.
3.  Reject the withdrawal if the requested amount exceeds the balance.
4.  Deduct the amount.
5.  Return `nil` if successful.

Example:

``` text
Wallet balance      = 5000
Withdrawal amount   = 2000
Remaining balance   = 3000
```

------------------------------------------------------------------------

# 21. Interfaces

An interface defines a set of method signatures. It specifies what
methods a type must provide, not how those methods work.

``` go
type WalletOperations interface {
    Deposit(amount float64) error
    Withdraw(amount float64) error
}
```

C# comparison:

``` csharp
public interface IWalletOperations
{
    void Deposit(decimal amount);
    void Withdraw(decimal amount);
}
```

## 21.1 Implicit interface implementation

In C#, a class commonly declares that it implements an interface:

``` csharp
public class Wallet : IWalletOperations
```

In Go, a type automatically satisfies an interface when it provides all
required methods with matching signatures.

Our Wallet has:

``` go
func (w *Wallet) Deposit(amount float64) error
func (w *Wallet) Withdraw(amount float64) error
```

Therefore, `*Wallet` satisfies `WalletOperations`. No explicit
`implements` declaration is required.

## 21.2 Interface usage

``` go
var operations WalletOperations = &myWallet

err := operations.Deposit(250)

if err != nil {
    fmt.Println(err)
} else {
    fmt.Println("Interface deposit successful")
}
```

This allows code to depend on an interface instead of directly depending
on a concrete implementation.

## 21.3 Interface vs Repository Pattern

An interface is a Go language feature. Repository Pattern is a software
design pattern.

An interface can be used to implement the Repository Pattern, but every
interface is not a repository.

Example:

``` go
type WalletRepository interface {
    GetByID(id int) (*Wallet, error)
    Update(wallet *Wallet) error
}
```

This repository interface can abstract database operations.

`WalletOperations`, by contrast, represents wallet business operations,
not database operations.

------------------------------------------------------------------------

# 22. Error handling

Go commonly uses explicit error return values.

``` go
err := myWallet.Withdraw(100000)

if err != nil {
    fmt.Println("Transaction failed:", err)
} else {
    fmt.Println("Transaction successful")
}
```

The `errors` package can create an error:

``` go
errors.New("insufficient wallet balance")
```

Important points:

-   `error` is a built-in interface type.
-   `nil` means no error.
-   The caller is responsible for checking returned errors.
-   Ordinary error handling does not use `throw` / `catch` in the C#
    style.

C# comparison:

``` csharp
try
{
    // perform operation
}
catch (Exception ex)
{
    Console.WriteLine(ex.Message);
}
```

The Go error-return pattern is explicit and is not exactly equivalent to
exceptions.

------------------------------------------------------------------------

# 23. Defer

A deferred function call runs when the surrounding function is about to
return.

Example from the Wallet Service:

``` go
defer fmt.Println("\nWallet Service program finished.")
```

Important points:

-   `defer` schedules a function call.
-   The deferred call runs when the surrounding function returns.
-   Deferred calls execute in last-in, first-out order.
-   It is commonly used for cleanup, such as closing files or releasing
    resources.

C# comparison: `defer` is not identical to `using` or `finally`, but it
can help perform cleanup when a function exits.

------------------------------------------------------------------------

# 24. Strings and fmt packages

## 24.1 strings.ToUpper

``` go
fmt.Println(strings.ToUpper("go programming"))
```

Output:

``` text
GO PROGRAMMING
```

`strings.ToUpper` converts a string to uppercase.

## 24.2 fmt package

The Phase 1 project used `fmt` for output and formatting.

Examples:

``` go
fmt.Println("Welcome to Go")
fmt.Print("Enter your name: ")
fmt.Printf("Balance: %.2f\n", 5000.0)
```

-   `Println` prints values and adds a newline.
-   `Print` prints without automatically adding a newline.
-   `Printf` formats output using format verbs.
-   `Sprintf` formats text and returns the formatted string instead of
    printing it.

C# comparison: - `fmt.Println` / `fmt.Print` are similar in purpose to
`Console.WriteLine` / `Console.Write`. - `fmt.Sprintf` is similar in
purpose to `string.Format` or interpolation, but the syntax differs.

------------------------------------------------------------------------

# 25. Main function and complete program flow

An executable Go program starts at:

``` go
func main() {
    // program execution begins here
}
```

The Phase 1 Wallet Service `main()` function brought together the
topics:

1.  Printed the application heading.
2.  Declared variables and constants.
3.  Demonstrated data types and zero values.
4.  Performed type conversion and operator examples.
5.  Used conditions and switch.
6.  Iterated with loops.
7.  Worked with arrays, slices and maps.
8.  Called functions and handled multiple return values.
9.  Used pointers.
10. Created a Wallet struct.
11. Called Deposit and Withdraw methods.
12. Used the WalletOperations interface.
13. Demonstrated error handling.
14. Used `defer`.
15. Used the `strings` package.

The original Phase 1 program printed a final message:

``` text
PHASE 1 PRACTICE COMPLETE
```

------------------------------------------------------------------------

# 26. Important learning notes

## 26.1 float64 and financial calculations

The Phase 1 example uses `float64` for learning basic wallet arithmetic.
Floating-point types can introduce precision issues in financial
calculations.

For a real financial application, consider integer minor units (for
example, paisa) or a suitable decimal library. Do not treat the learning
example as production-ready financial logic.

## 26.2 Pointer receiver

`*Wallet` lets methods modify the original Wallet struct. A value
receiver receives a copy.

## 26.3 Implicit interfaces

A Go type satisfies an interface automatically when it provides the
required methods with matching signatures.

## 26.4 Errors

Go normally returns errors explicitly. The caller checks whether the
returned error is `nil`.

------------------------------------------------------------------------

# 27. Phase 1 revision checklist

Use this checklist to track your understanding:

-   [ ] Go program structure and package main
-   [ ] Imports and standard library packages
-   [ ] Variables and short declarations
-   [ ] Constants
-   [ ] Data types and zero values
-   [ ] Type conversion
-   [ ] Operators
-   [ ] if / else and switch
-   [ ] for loops and range
-   [ ] Arrays
-   [ ] Slices and append
-   [ ] Maps
-   [ ] Functions
-   [ ] Multiple return values
-   [ ] Pointers and dereferencing
-   [ ] Structs
-   [ ] Methods and receivers
-   [ ] Pointer receiver vs value receiver
-   [ ] Deposit and Withdraw methods
-   [ ] Interfaces
-   [ ] Implicit interface implementation
-   [ ] Interface vs Repository Pattern
-   [ ] Error handling
-   [ ] Defer
-   [ ] strings and fmt packages
-   [ ] Main function and program flow

------------------------------------------------------------------------

# 28. Phase 1 completion summary

**Phase 1 --- Go Programming Fundamentals** established the foundation
for the Wallet Service learning project.

We learned the syntax and core building blocks of Go and compared them
with familiar C# / .NET concepts.

**Next:** Phase 2 --- Packages, Modules & Project Structure.

In Phase 2, we take the fundamentals out of a single-file learning
example and learn how to organize Go code into packages, manage modules,
import code, and structure a larger application.
