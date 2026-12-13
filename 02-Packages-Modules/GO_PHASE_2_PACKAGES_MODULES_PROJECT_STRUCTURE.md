# Go Learning Roadmap --- Phase 2

## Packages, Modules & Project Structure

**Project:** `wallet-service`\
**Language:** Go\
**Related background:** C# / .NET comparisons\
**Status:** Learning and implementation guide

------------------------------------------------------------------------

## 1. Phase 2 ka maqsad

Phase 1 mein humne Go language ke fundamentals seekhe: variables, data
types, conditions, loops, arrays, slices, maps, functions, pointers,
structs, methods, interfaces aur basic error handling.

Phase 2 mein hum seekhenge ke Go application ko multiple files aur
packages mein kaise organize karte hain. Hum `wallet-service` project ko
use karte hue package boundaries, module management, imports, exported
identifiers, initialization aur useful Go commands samjhenge.

> Important: `profile.go` mein Exported vs Unexported ka example Phase 2
> ka sirf ek topic hai; woh poora Phase 2 nahi hai.

## 2. Final learning project structure

Neeche woh structure hai jo is guide ke practical exercises ke liye use
hoga. Existing Phase 1 `main.go` ko replace mat karna. Usmein Phase 2 ka
integration section add karna hai.

``` text
wallet-service/
│
├── go.mod
├── go.sum                         # dependencies use hone par generate ho sakti hai
│
├── main.go                        # existing application entry point
├── wallet.go                      # existing Phase 1 file; inspect before changing
│
├── wallet/
│   ├── profile.go                 # Profile + exported/unexported examples
│   ├── wallet.go                  # Wallet operations
│   └── init.go                    # package initialization example
│
├── internal/
│   └── helpers/
│       └── helper.go              # internal package example
│
├── phase1-backup.txt
└── GO_COMMANDS_NOTES.md
```

### Project structure diagram

``` text
main.go (package main)
   |
   | imports
   +--------------------------+
   |                          |
   v                          v
wallet (package)       internal/helpers
   |                          |
   +-- profile.go             +-- helper.go
   +-- wallet.go
   +-- init.go
```

-   `main.go` application ka entry point hai.
-   `wallet/` ek separate package directory hai.
-   `profile.go`, `wallet.go` aur `init.go` sab `package wallet` hain.
-   `internal/helpers/` ek alag package hai.
-   `go.mod` root module path define karta hai.

**Note:** `cmd/` folder ka concept bhi samajhna useful hai, lekin abhi
existing `main.go` ko move nahi karenge. Multiple executable
applications banane ki zaroorat aaye toh `cmd/wallet-api/main.go` jaisa
structure introduce kar sakte hain.

------------------------------------------------------------------------

# 3. Packages in Go

## 3.1 Package kya hota hai?

Go package related Go source files ka group hota hai. Har `.go` file ke
start par package declaration hoti hai.

Example:

``` go
package wallet
```

Iska matlab file `wallet` package ka hissa hai.

### `package main` vs custom package

``` go
package main
```

-   `main` package executable application ke liye hota hai.
-   Executable program ka entry-point function `func main()` hota hai.

``` go
package wallet
```

-   `wallet` ek normal/custom package hai.
-   Is package ko doosre packages import kar sakte hain, agar module
    path aur visibility rules allow karte hon.

### C# comparison

C# mein namespaces related types ko logically group karte hain. Go
package ka role related code ko group karna hai, lekin Go package
directory-based hota hai. Namespace aur Go package exactly same cheez
nahi hain.

## 3.2 Multiple files in one package

Ek hi directory mein multiple `.go` files same package declaration use
kar sakti hain.

``` text
wallet/
├── profile.go
├── wallet.go
└── init.go
```

Teeno files ke top par:

``` go
package wallet
```

In files ko ek doosre ko import nahi karna hota. Same package ki files
ek doosre ke identifiers use kar sakti hain, including unexported
identifiers.

**C# comparison:** Ek namespace ke andar multiple `.cs` files mein
classes define karna conceptually similar hai. Go mein package
membership directory aur package declaration se decide hoti hai.

------------------------------------------------------------------------

# 4. Exported vs Unexported Identifiers

Go mein identifier ka first character uski visibility decide karta hai.

-   Capital letter (`A-Z`) = exported; doosre packages se accessible.
-   Lowercase letter (`a-z`) = unexported; sirf same package ke code se
    accessible.

C# mein `public`, `private` aur `internal` keywords hote hain. Go mein
package-level export rule identifier ke first letter se decide hota hai.

## 4.1 `wallet/profile.go`

Existing profile code ko is complete example se replace kar sakte ho:

``` go
package wallet

import "fmt"

// ============================================================================
// PHASE 2: PACKAGES, MODULES & PROJECT STRUCTURE
// TOPIC: EXPORTED VS UNEXPORTED IDENTIFIERS
// FILE: wallet/profile.go
// ============================================================================

// Profile is exported because its name starts with capital P.
//
// C# comparison:
// Conceptually similar to a public type, although Go uses a struct
// rather than a traditional class.
type Profile struct {
    // Exported fields: other packages can access these fields.
    // C# comparison: public properties/fields.
    Owner  string
    City   string
    Active bool

    // Unexported field: only code in package wallet can access it.
    // C# comparison: it hides implementation details, but Go's
    // visibility boundary is the package, not an individual class.
    internalID int
}

// NewProfile is exported and can be called from another package.
// Example: wallet.NewProfile("Huzaifa", "Karachi")
func NewProfile(owner string, city string) Profile {
    return Profile{
        Owner:      owner,
        City:       city,
        Active:     true,
        internalID: 101,
    }
}

// getInternalID is unexported.
// It can be called only by code in package wallet.
func getInternalID() int {
    return 101
}

// DisplayProfile is an exported method.
// The receiver (p Profile) associates this method with Profile.
//
// C# comparison:
// Similar in purpose to a public instance method.
//
// This is a value receiver: p is a copy of the Profile value.
// That is fine because this method only reads and prints fields.
func (p Profile) DisplayProfile() {
    fmt.Println("Owner:", p.Owner)
    fmt.Println("City:", p.City)
    fmt.Println("Active:", p.Active)
    fmt.Println("Internal ID:", p.internalID)
}

// getOwner is an unexported method.
// It can be used inside package wallet, but not called directly
// from package main.
func (p Profile) getOwner() string {
    return p.Owner
}

// GetProfileInformation is exported.
// It calls an unexported function internally. This is allowed because
// both functions belong to the same package.
func GetProfileInformation() {
    id := getInternalID()
    fmt.Println("Profile Internal ID:", id)
}

// GetOwnerName is an exported method that safely exposes the owner
// through a method, without exporting every internal implementation detail.
func (p Profile) GetOwnerName() string {
    return p.getOwner()
}
```

### Important correction / understanding

Go unexported identifiers are not exactly the same as C# `private`. An
unexported identifier is accessible to all code in the same Go package,
even if it is in another file. C# `private` is normally scoped to the
containing type.

------------------------------------------------------------------------

# 5. Go Modules: `go.mod` and `go.sum`

## 5.1 Module kya hota hai?

A Go module is a collection of Go packages managed together through a
`go.mod` file.

Tumhare project ka module path pehle se `wallet-service` hai. Isliye
custom wallet package ka import path:

``` go
import "wallet-service/wallet"
```

Actual `go.mod` file ko check karo. Existing `go` version line ko bina
wajah change mat karna.

Example:

``` go
module wallet-service

go 1.27.5
```

Version line tumhari installed Go version aur existing project
configuration ke mutabiq ho sakti hai.

## 5.2 `go.mod` ka role

`go.mod` mein: - module path hota hai; - Go language version directive
hoti hai; - required external modules ki dependency information ho sakti
hai.

C# comparison: `.csproj` project identity aur NuGet package references
manage karta hai. `go.mod` ka role kuch had tak comparable hai, lekin
format aur dependency resolution mechanism different hain.

## 5.3 `go.sum` ka role

-   `go.sum` downloaded module versions ke cryptographic checksums
    record karta hai.
-   Har simple project mein `go.sum` zaroori nahi ke immediately exist
    kare.
-   Dependencies add/download hone par generate ya update ho sakta hai.
-   `go.mod` dependency requirements declare karta hai; `go.sum`
    integrity verification mein help karta hai.

## 5.4 Useful module commands

``` powershell
# New module initialize karne ke liye.
# Tumhare project mein ye pehle hi ho chuka hai; dobara run mat karna.
go mod init wallet-service

# Dependencies ko add/remove aur tidy karna.
go mod tidy

# Current module path dekhna.
go list -m

# Module dependencies list karna.
go list -m all

# Downloaded modules verify karna.
go mod verify
```

C# comparison: - `go mod tidy` ka kuch role `dotnet restore` ke workflow
se milta-julta hai. - Go modules NuGet nahi hain; ye Go ka apna
dependency management system hai.

------------------------------------------------------------------------

# 6. Importing Packages

## 6.1 Standard library import

``` go
import "fmt"
```

`fmt` Go standard library ka package hai.

## 6.2 Custom package import

``` go
import "wallet-service/wallet"
```

Ye `wallet-service` module ke andar `wallet` directory ko import karta
hai.

## 6.3 Multiple imports

``` go
import (
    "fmt"
    "errors"

    "wallet-service/wallet"
)
```

`gofmt` imports ko format aur organize karne mein help karta hai.

## 6.4 Import alias

``` go
import (
    "fmt"

    walletpkg "wallet-service/wallet"
)
```

Usage:

``` go
newWallet := walletpkg.NewWallet("Huzaifa")
fmt.Println(newWallet.Owner)
```

C# comparison:

``` csharp
using WalletAlias = MyApplication.Wallet;
```

Go import alias aur C# using alias ka purpose similar hai.

## 6.5 Blank import

``` go
import _ "some/package"
```

Blank import package initialization side effects ke liye use hota hai,
jab imported package ke exported identifiers directly use nahi karne
hote. Database drivers is pattern ka common example hain.

`some/package` placeholder hai; ise literal project code mein paste nahi
karna.

## 6.6 Circular imports

Agar package A package B ko import kare aur package B package A ko
import kare, Go circular import error deta hai.

Possible solutions: - dependency direction ko redesign karo; - shared
functionality ko third package mein move karo; - packages ke
responsibilities ko separate rakho.

------------------------------------------------------------------------

# 7. Package initialization and `init()`

Go ka `init()` special function hai. Package initialize hone par Go ise
automatically execute karta hai. Isko manually call nahi karte.

## `wallet/init.go`

``` go
package wallet

import "fmt"

// packageStatus is a package-level variable.
// It belongs to the wallet package, not to an individual Wallet.
var packageStatus = "Wallet package initialized"

// init runs automatically when this package is initialized.
func init() {
    fmt.Println("[INIT] Wallet package is initializing...")
    packageStatus = "Wallet package is ready"
}

// GetPackageStatus is exported so another package can read the status.
func GetPackageStatus() string {
    return packageStatus
}
```

### Initialization sequence

Simplified model:

1.  Imported dependencies initialize before the importing package.
2.  Package-level variables are initialized.
3.  The package's `init()` functions execute.
4.  Once application packages are initialized, `main()` executes.

A package can have more than one `init()` function. Avoid depending on
file-name ordering for business logic.

### C# comparison

C# static field initialization and static constructors are conceptually
related, but Go's package initialization rules are not identical.

------------------------------------------------------------------------

# 8. `internal` and `cmd` directories

## 8.1 `internal` directory

Go gives directories named `internal` a special import restriction.
Packages inside an `internal` directory can only be imported by code
within the permitted parent directory tree.

Example:

``` text
wallet-service/
├── internal/
│   └── helpers/
│       └── helper.go
├── wallet/
└── main.go
```

### `internal/helpers/helper.go`

``` go
package helpers

// FormatOwner is exported within this package.
// The package itself is restricted by the internal directory rule.
func FormatOwner(owner string) string {
    return "Wallet Owner: " + owner
}
```

Import from the same module:

``` go
import "wallet-service/internal/helpers"
```

Usage:

``` go
formatted := helpers.FormatOwner("Huzaifa")
```

### C# comparison

C# `internal` keyword assembly-level visibility provide karta hai. Go ka
`internal` directory rule directory-tree based hai. Dono exactly same
nahi hain.

## 8.2 `cmd` directory

`cmd` conventionally executable applications ke entry points organize
karne ke liye use hota hai.

Example:

``` text
cmd/
└── wallet-api/
    └── main.go
```

Agar future mein multiple executables hon:

``` text
cmd/
├── wallet-api/
│   └── main.go
└── wallet-worker/
    └── main.go
```

Abhi existing Phase 1 root `main.go` ko move karne ki zaroorat nahi.
`cmd` ko samajhna is Phase ka learning topic hai; hum ise future API
project mein use kar sakte hain.

------------------------------------------------------------------------

# 9. Go commands for package and module management

  Command            Purpose
  ------------------ --------------------------------
  `go version`       Installed Go version
  `go env GOROOT`    Go installation directory
  `go env GOPATH`    Go workspace path
  `go env GOMOD`     Active `go.mod` path
  `go list ./...`    Module ke packages list
  `go run .`         Current main package run
  `go build .`       Current package build
  `go build ./...`   All packages build
  `go test ./...`    All packages ke tests run
  `go vet ./...`     Suspicious code patterns check
  `go mod tidy`      Module dependencies tidy
  `go mod verify`    Module checksums verify
  `gofmt -w .`       Go files format

C# / .NET comparisons: - `go build ./...` broadly comparable to building
projects in a solution, though command semantics differ. -
`go test ./...` comparable to `dotnet test`. - `go vet ./...` is a
static analysis tool, not a direct replacement for every .NET analyzer.

------------------------------------------------------------------------

# 10. Wallet package: second file example

## `wallet/wallet.go`

This is a separate file in the same `wallet` package. It does not import
`profile.go`.

``` go
package wallet

import "errors"

// Wallet represents a user's wallet.
type Wallet struct {
    Owner   string
    Balance float64
    Active  bool
}

// NewWallet creates a new wallet.
func NewWallet(owner string) Wallet {
    return Wallet{
        Owner:   owner,
        Balance: 0,
        Active:  true,
    }
}

// Deposit modifies the original Wallet using a pointer receiver.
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

// GetBalance returns the current balance.
func (w Wallet) GetBalance() float64 {
    return w.Balance
}
```

**C# comparison:** `Wallet` struct data ko hold karta hai, methods
receiver ke through associate hote hain. Pointer receiver original value
modify karta hai. C# mein instance method normally object ki state
modify kar sakta hai; Go mein receiver choice explicitly samajhna
important hai.

> Financial calculation note: `float64` yahan learning ke liye hai.
> Production financial systems mein integer minor units ya suitable
> decimal representation use karo.

------------------------------------------------------------------------

# 11. `main.go` integration

Tumhare existing `main.go` mein Phase 1 ka code hai. Use delete ya
replace mat karna.

Existing imports mein required custom packages add karo:

``` go
import (
    "fmt"

    "wallet-service/internal/helpers"
    "wallet-service/wallet"
)
```

Agar existing imports mein `fmt` already hai, duplicate mat likhna.
Saare imports ek hi import block mein merge karo.

Apne existing `main()` ke andar Phase 2 practical section add karo:

``` go
// ============================================================================
// PHASE 2: PACKAGE INTEGRATION
// ============================================================================

fmt.Println("\n--- WALLET PACKAGE ---")

userWallet := wallet.NewWallet("Huzaifa")
fmt.Println("Owner:", userWallet.Owner)
fmt.Println("Initial Balance:", userWallet.GetBalance())

err := userWallet.Deposit(5000)
if err != nil {
    fmt.Println("Deposit Error:", err)
} else {
    fmt.Println("Deposit Successful")
}

err = userWallet.Withdraw(1500)
if err != nil {
    fmt.Println("Withdrawal Error:", err)
} else {
    fmt.Println("Withdrawal Successful")
}

fmt.Println("Final Balance:", userWallet.GetBalance())

// Profile functionality from the same wallet package.
fmt.Println("\n--- PROFILE PACKAGE ---")

userProfile := wallet.NewProfile("Huzaifa", "Karachi")
userProfile.DisplayProfile()

// Exported function internally calls an unexported function.
wallet.GetProfileInformation()

// Package initialization status.
fmt.Println("\n--- PACKAGE INITIALIZATION ---")
fmt.Println(wallet.GetPackageStatus())

// Function from the internal helper package.
fmt.Println("\n--- INTERNAL PACKAGE ---")
fmt.Println(helpers.FormatOwner(userWallet.Owner))
```

Expected Phase 2 output (Phase 1 ke output ke baad):

``` text
[INIT] Wallet package is initializing...

--- WALLET PACKAGE ---
Owner: Huzaifa
Initial Balance: 0
Deposit Successful
Withdrawal Successful
Final Balance: 3500

--- PROFILE PACKAGE ---
Owner: Huzaifa
City: Karachi
Active: true
Internal ID: 101
Profile Internal ID: 101

--- PACKAGE INITIALIZATION ---
Wallet package is ready

--- INTERNAL PACKAGE ---
Wallet Owner: Huzaifa
```

`init()` ka message `main()` se pehle print hoga. Exact total output
tumhare existing Phase 1 code par depend karega.

------------------------------------------------------------------------

# 12. Phase 2 verification checklist

Project root se PowerShell commands run karo:

``` powershell
# Format Go files
gofmt -w .

# List packages in the module
go list ./...

# Build all packages
go build ./...

# Run tests for all packages
go test ./...

# Run static analysis
go vet ./...

# Run the root application
go run .
```

Expected package list:

``` text
wallet-service
wallet-service/internal/helpers
wallet-service/wallet
```

`go test ./...` par `[no test files]` aa sakta hai agar abhi test files
nahi banayi. Ye failure nahi hai.

------------------------------------------------------------------------

# 13. Phase 2 learning checklist

Phase 2 tab complete mark karna jab tum: - \[ \] `package main` aur
custom packages ka difference explain kar sako. - \[ \] Same package ki
multiple files organize kar sako. - \[ \] Exported aur unexported
identifiers explain kar sako. - \[ \] `go.mod` aur `go.sum` ka role
samjha sako. - \[ \] Standard library aur custom packages import kar
sako. - \[ \] Import alias aur blank import samajh sako. - \[ \]
Circular import problem explain kar sako. - \[ \] `init()` aur package
initialization samajh sako. - \[ \] `internal` aur `cmd` directory
conventions samajh sako. - \[ \] Go package commands run kar sako. - \[
\] Wallet Service integration successfully build aur run kar sako.

## Phase 2 vs C# quick revision

  -----------------------------------------------------------------------
  Go                                  C# / .NET conceptual comparison
  ----------------------------------- -----------------------------------
  Package                             Namespace (not identical)

  `go.mod`                            `.csproj` (not identical)

  `go.sum`                            Dependency integrity metadata

  `import`                            `using`

  Import alias                        `using Alias = ...`

  Exported identifier                 `public`

  Unexported identifier               Package-scoped visibility; not
                                      exactly `private`

  `init()`                            Static initialization (not
                                      identical)

  `internal/` directory               Some similarity to assembly
                                      `internal`

  `cmd/`                              Executable project entry points
  -----------------------------------------------------------------------

------------------------------------------------------------------------

# 14. Phase 2 completion declaration

**Phase 2 -- Packages, Modules & Project Structure** covers:

1.  Packages and package declaration
2.  Multiple files in one package
3.  Modules and dependency management
4.  Imports and aliases
5.  Exported and unexported identifiers
6.  Package initialization
7.  `internal` and `cmd` project organization
8.  Go package and module commands
9.  Practical Wallet Service integration

**Phase 2 is ready for completion once the project files are implemented
and the verification commands pass.**

Next phase:

**Phase 3 -- Struct Embedding & Composition**

In Phase 3, we will learn how Go uses composition instead of traditional
class inheritance, with comparisons to C# inheritance and interfaces.
