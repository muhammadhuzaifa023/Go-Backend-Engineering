# Go Learning Roadmap --- Phase 3

## Struct Embedding & Composition

**Project:** Wallet Service\
**Language:** Go (Golang)\
**Approach:** Go concepts with C# / .NET comparisons\
**Prerequisites:** Phase 1 --- Programming Fundamentals; Phase 2 ---
Packages, Modules & Project Structure

------------------------------------------------------------------------

# 1. Phase 3 ka maqsad

Phase 3 mein hum seekhenge ke Go mein multiple structs aur interfaces ko
combine karke reusable designs kaise banaye jaate hain.

C# mein class inheritance available hai. Go mein traditional
struct/class inheritance nahi hoti. Go composition ko prefer karta hai:
ek struct doosre struct ko embed ya contain kar sakta hai.

Hum existing Wallet Service project ko extend karenge. Phase 1 aur Phase
2 ka code preserve rahega. Practical implementation ke liye pehle ek new
file banayenge, existing files overwrite nahi karenge.

## Learning outcomes

Phase 3 complete hone ke baad tum:

1.  Struct embedding samajh sako ge.
2.  Composition over inheritance explain kar sako ge.
3.  Nested structs aur named fields use kar sako ge.
4.  Method promotion samajh sako ge.
5.  Embedded fields aur promoted methods access kar sako ge.
6.  Interface composition implement kar sako ge.
7.  Go composition ko C# inheritance/composition se compare kar sako ge.
8.  Wallet Service mein in concepts ka practical example bana sako ge.

# 2. Phase 3 topics and progress tracker

  \#   Topic                                     Status
  ---- ----------------------------------------- ---------
  1    Struct Embedding                          Pending
  2    Composition over Inheritance              Pending
  3    Nested Structs                            Pending
  4    Named Fields vs Embedded Fields           Pending
  5    Method Promotion                          Pending
  6    Pointer Receivers and Method Sets         Pending
  7    Interface Composition                     Pending
  8    C# Inheritance vs Go Composition          Pending
  9    Wallet Service Practical Implementation   Pending
  10   Build, Run and Verification               Pending

Mark a topic complete only after understanding it, implementing the
related code, and running the relevant checks.

# 3. Struct Embedding

## 3.1 What is struct embedding?

Go allows a struct type to be embedded inside another struct without
specifying a separate field name. The embedded type's name becomes the
field name, and eligible fields and methods can be promoted.

``` go
package main

import "fmt"

type Profile struct {
    Name string
    City string
}

type Wallet struct {
    Owner   string
    Balance float64
    Profile
}

func main() {
    userWallet := Wallet{
        Owner:   "Huzaifa",
        Balance: 5000,
        Profile: Profile{
            Name: "Huzaifa",
            City: "Karachi",
        },
    }

    fmt.Println(userWallet.Owner)
    fmt.Println(userWallet.Name)          // Promoted field
    fmt.Println(userWallet.Profile.Name)  // Explicit field path
}
```

Explanation: - `Wallet` and `Profile` are separate struct types. -
`Profile` is embedded inside `Wallet`. - `userWallet.Name` is promoted
field access. - `userWallet.Profile.Name` is explicit access. -
Embedding does not create a traditional inheritance relationship.

## 3.2 C# comparison

C# inheritance:

``` csharp
public class Profile
{
    public string Name { get; set; }
    public string City { get; set; }
}

public class Wallet : Profile
{
    public decimal Balance { get; set; }
}
```

Go embedding:

``` go
type Wallet struct {
    Balance float64
    Profile
}
```

The syntax and type-system behavior are different. Go embedding promotes
eligible fields and methods; it does not make `Wallet` a subclass of
`Profile`.

# 4. Composition over Inheritance

Composition means building a larger type by including other types as
fields.

``` go
type Address struct {
    City    string
    Country string
}

type ContactInfo struct {
    Email   string
    Phone   string
    Address Address
}

type Customer struct {
    Name    string
    Contact ContactInfo
}
```

Access the nested data:

``` go
customer.Contact.Email
customer.Contact.Address.City
```

Why use composition? - Reuse data structures. - Group related
information. - Keep large types organized. - Avoid rigid inheritance
hierarchies.

C# also supports composition, for example a `Customer` class containing
a `ContactInfo` property. Go does not prohibit composition in C#;
composition is simply a common Go design approach.

# 5. Nested Structs

A nested struct is a struct stored as a named field inside another
struct.

``` go
package main

import "fmt"

type Address struct {
    Street  string
    City    string
    Country string
}

type ContactInfo struct {
    Email   string
    Phone   string
    Address Address
}

type Customer struct {
    Name    string
    Contact ContactInfo
}

func main() {
    customer := Customer{
        Name: "Huzaifa",
        Contact: ContactInfo{
            Email: "huzaifa@example.com",
            Phone: "03000000000",
            Address: Address{
                Street:  "University Road",
                City:    "Karachi",
                Country: "Pakistan",
            },
        },
    }

    fmt.Println("Name:", customer.Name)
    fmt.Println("Email:", customer.Contact.Email)
    fmt.Println("City:", customer.Contact.Address.City)
}
```

`Contact` and `Address` are named fields, so access them through their
field paths.

# 6. Named Fields vs Embedded Fields

## Named field

``` go
type Wallet struct {
    Profile Profile
}
```

Access:

``` go
wallet.Profile.Name
```

## Embedded field

``` go
type Wallet struct {
    Profile
}
```

Access:

``` go
wallet.Name
wallet.Profile.Name
```

  -----------------------------------------------------------------------
  Named field                         Embedded field
  ----------------------------------- -----------------------------------
  Has an explicit field name          Embedded type name becomes the
                                      field name

  `wallet.Profile.Name`               `wallet.Name` may be promoted

  Composition                         Composition with field/method
                                      promotion
  -----------------------------------------------------------------------

# 7. Method Promotion

When a struct embeds another type, eligible methods of the embedded type
can be promoted and called through the outer struct.

``` go
package main

import "fmt"

type Profile struct {
    Name string
}

func (p Profile) DisplayProfile() {
    fmt.Println("Profile Name:", p.Name)
}

type Wallet struct {
    Balance float64
    Profile
}

func main() {
    userWallet := Wallet{
        Balance: 5000,
        Profile: Profile{Name: "Huzaifa"},
    }

    userWallet.DisplayProfile()         // Promoted method
    userWallet.Profile.DisplayProfile() // Explicit method call
}
```

`DisplayProfile()` is declared on `Profile`. Since `Wallet` embeds
`Profile`, the method can be called through `Wallet`.

## 7.1 Pointer receiver and method promotion

``` go
type Balance struct {
    Amount float64
}

func (b *Balance) Add(amount float64) {
    b.Amount += amount
}

type Account struct {
    Balance
}
```

For an addressable variable, Go can automatically take its address for a
pointer-receiver method call where permitted:

``` go
account := Account{}
account.Add(500)
```

This is related to method sets. `Account` and `*Account` do not have
identical method sets. This distinction matters when checking whether a
value or pointer satisfies an interface.

# 8. Interface Composition

Go interfaces can embed other interfaces. This combines smaller method
sets into a larger interface.

``` go
type WalletReader interface {
    GetBalance() float64
}

type WalletWriter interface {
    Deposit(amount float64) error
    Withdraw(amount float64) error
}

type WalletService interface {
    WalletReader
    WalletWriter
}
```

`WalletService` requires all three methods.

C# comparison:

``` csharp
public interface IWalletReader
{
    decimal GetBalance();
}

public interface IWalletWriter
{
    void Deposit(decimal amount);
}

public interface IWalletService : IWalletReader, IWalletWriter
{
}
```

Go types satisfy interfaces implicitly: a type with the required methods
satisfies the interface without an explicit `implements` declaration.

# 9. Phase 3 practical project --- Wallet Service

## 9.1 Current project structure

After Phase 2, the project is approximately:

``` text
wallet-service/
├── Golang Documentation/
│   ├── GO_PHASE_1_PROGRAMMING_FUNDAMENTALS.md
│   └── GO_PHASE_2_PACKAGES_MODULES_PROJECT_STRUCTURE.md
├── internal/
│   └── helpers/
│       └── helper.go
├── wallet/
│   ├── profile.go
│   ├── wallet.go
│   └── init.go
├── go.mod
├── main.go
├── wallet.go
└── phase1-backup.txt
```

## 9.2 New Phase 3 file

Create a new file inside the existing `wallet` folder:

``` text
wallet/
├── profile.go
├── wallet.go
├── init.go
└── composition.go   // New Phase 3 file
```

The new file will also use `package wallet`. Go files in the same
directory can share package-level identifiers without importing each
other.

## 9.3 Practical implementation

The following is the planned Phase 3 example. Study the concepts first,
then implement it in `wallet/composition.go`.

``` go
package wallet

import "fmt"

// ============================================================================
// PHASE 3: STRUCT EMBEDDING & COMPOSITION
// FILE: wallet/composition.go
// ============================================================================

// Address stores address details.
type Address struct {
    Street  string
    City    string
    Country string
}

// ContactInfo groups contact-related information.
// Address is a named, nested struct field.
type ContactInfo struct {
    Email   string
    Phone   string
    Address Address
}

// AuditInfo stores basic audit information.
type AuditInfo struct {
    CreatedBy string
    UpdatedBy string
}

// WalletAccount combines existing Wallet and Profile types.
//
// Wallet and Profile are embedded fields.
// Contact and Audit are named fields.
type WalletAccount struct {
    Wallet
    Profile
    Contact ContactInfo
    Audit   AuditInfo
}

// NewWalletAccount creates a WalletAccount using composition.
func NewWalletAccount(owner, city string) WalletAccount {
    return WalletAccount{
        Wallet:  NewWallet(owner),
        Profile: NewProfile(owner, city),

        Contact: ContactInfo{
            Email: "huzaifa@example.com",
            Phone: "03000000000",
            Address: Address{
                Street:  "University Road",
                City:    city,
                Country: "Pakistan",
            },
        },

        Audit: AuditInfo{
            CreatedBy: owner,
            UpdatedBy: owner,
        },
    }
}

// GetAccountSummary reads embedded and nested data.
func (a WalletAccount) GetAccountSummary() string {
    return fmt.Sprintf(
        "Owner: %s | City: %s | Balance: %.2f | Email: %s",
        a.Owner,
        a.City,
        a.GetBalance(),
        a.Contact.Email,
    )
}

// DisplayAccount demonstrates method promotion from Profile.
func (a WalletAccount) DisplayAccount() {
    fmt.Println("Account Summary:", a.GetAccountSummary())

    // DisplayProfile belongs to Profile and is promoted here.
    a.DisplayProfile()
}

// WalletReader defines read operations.
type WalletReader interface {
    GetBalance() float64
}

// WalletWriter defines wallet modification operations.
type WalletWriter interface {
    Deposit(amount float64) error
    Withdraw(amount float64) error
}

// WalletService composes smaller interfaces.
type WalletService interface {
    WalletReader
    WalletWriter
}

// Compile-time check: *WalletAccount should satisfy WalletService.
// WalletAccount promotes the methods of its embedded Wallet.
var _ WalletService = (*WalletAccount)(nil)
```

### Important notes about the practical code

1.  `Wallet` and `Profile` already exist in the `wallet` package. Do not
    declare duplicate types.
2.  `WalletAccount` embeds both existing types.
3.  `ContactInfo` and `Address` demonstrate nested structs.
4.  `a.Owner`, `a.City`, and `a.GetBalance()` demonstrate promoted
    fields/methods.
5.  `a.Contact.Email` demonstrates named nested-field access.
6.  `WalletService` composes smaller interfaces.
7.  The compile-time assertion checks whether `*WalletAccount` satisfies
    `WalletService`.
8.  This is a learning example, not a production financial model. The
    existing `float64` balance is retained for continuity; real monetary
    calculations should use integer minor units or a suitable decimal
    type.

# 10. main.go integration plan

After `composition.go` compiles, add a separate Phase 3 section inside
the existing `main()` function. Do not create a second `main()`
function.

The current project imports the wallet package with the alias
`walletpkg`. Continue using that alias.

``` go
// ============================================================================
// PHASE 3 START
// STRUCT EMBEDDING & COMPOSITION
// ============================================================================

fmt.Println("\\n--- PHASE 3: STRUCT COMPOSITION ---")

account := walletpkg.NewWalletAccount("Huzaifa", "Karachi")

// Promoted fields from embedded structs.
fmt.Println("Owner:", account.Owner)
fmt.Println("City:", account.City)

// Nested struct access.
fmt.Println("Email:", account.Contact.Email)
fmt.Println("Address:", account.Contact.Address.City)

// Promoted method from embedded Wallet.
err = account.Deposit(2000)
if err != nil {
    fmt.Println("Deposit Error:", err)
}

// Interface composition.
var service walletpkg.WalletService = &account

fmt.Println("Balance:", service.GetBalance())

account.DisplayAccount()

// ============================================================================
// PHASE 3 END
// ============================================================================
```

# 11. Expected output

With the sample values above, the Phase 3 section should show
information similar to:

``` text
--- PHASE 3: STRUCT COMPOSITION ---
Owner: Huzaifa
City: Karachi
Email: huzaifa@example.com
Address: Karachi
Balance: 2000
Account Summary: Owner: Huzaifa | City: Karachi | Balance: 2000.00 | Email: huzaifa@example.com
Profile Name: Huzaifa
```

The exact profile display text should match the existing
`DisplayProfile()` implementation in `profile.go`.

# 12. Phase 3 commands

Run these from the project root:

``` powershell
# Format the new file
gofmt -w .\\wallet\\composition.go

# Build all packages
go build ./...

# Run package tests
go test ./...

# Static analysis
go vet ./...

# Run the application
go run .
```

Do not mark Phase 3 complete just because the file exists. Confirm that
the build and application run successfully.

# 13. Go vs C# comparison

  -----------------------------------------------------------------------
  Concept                 Go                      C# / .NET
  ----------------------- ----------------------- -----------------------
  Data grouping           `struct`                `class` / `struct`

  Traditional inheritance Not supported for       Supported for classes
                          structs                 

  Reuse through           Struct fields and       Object composition
  composition             embedding               

  Embedded fields         Promoted field access   No direct equivalent
                          may be available        

  Method promotion        Through embedded fields Inheritance has
                                                  different member lookup
                                                  rules

  Nested data             Struct fields           Properties / nested
                                                  objects

  Interface composition   Embed interfaces        Interface inheritance

  Interface               Implicit                Explicit declaration
  implementation                                  using `: IInterface`
  -----------------------------------------------------------------------

# 14. Common mistakes to avoid

1.  **Assuming embedding is inheritance:** Embedding does not create a
    traditional parent-child class hierarchy.
2.  **Duplicating existing types:** `Wallet` and `Profile` already exist
    in the package. Reuse them.
3.  **Confusing named and embedded fields:** `Contact ContactInfo` is a
    named field; `Wallet` is an embedded field.
4.  **Ignoring method sets:** Pointer receiver methods affect whether a
    value or pointer satisfies an interface.
5.  **Using the wrong import alias:** If `main.go` imports the package
    as `walletpkg`, call `walletpkg.NewWalletAccount()`.
6.  **Overwriting Phase 1/2 code:** Add a new file for Phase 3 and
    preserve earlier work.
7.  **Assuming interface inheritance:** Go interface embedding composes
    method sets; it does not create class inheritance.

# 15. Phase 3 revision checklist

-   [ ] I understand Struct Embedding.
-   [ ] I can explain Composition over Inheritance.
-   [ ] I can create Nested Structs.
-   [ ] I understand Named Fields vs Embedded Fields.
-   [ ] I understand Method Promotion.
-   [ ] I understand Pointer Receiver method promotion.
-   [ ] I can compose multiple interfaces.
-   [ ] I can explain Go Composition vs C# Inheritance.
-   [ ] I have implemented `wallet/composition.go`.
-   [ ] I have integrated Phase 3 in `main.go`.
-   [ ] `gofmt`, `go build`, `go test`, `go vet`, and `go run` have been
    checked.

# 16. Phase 3 completion criteria

Phase 3 will be complete when:

1.  All core concepts have been studied.
2.  `wallet/composition.go` compiles.
3.  The WalletAccount example demonstrates embedded and nested structs.
4.  Promoted methods work as expected.
5.  The composed interface is satisfied.
6.  Phase 3 integration runs from the existing `main.go`.
7.  Verification commands complete without build or vet errors.

**Next phase:** Phase 4 --- Go Error Handling, Custom Errors & Error
Wrapping (to be planned after Phase 3 review).
