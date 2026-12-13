package wallet

import "fmt"

// ============================================================================
// PHASE 2: PACKAGES, MODULES & PROJECT STRUCTURE
// TOPIC: EXPORTED VS UNEXPORTED IDENTIFIERS
// ============================================================================
//
// In Go, the first letter of an identifier determines its visibility.
//
// 1. Capital letter (A-Z) = EXPORTED
//    Accessible from other packages.
//
// 2. Small letter (a-z) = UNEXPORTED
//    Accessible only within the same package.
//
// C# COMPARISON:
// C# uses access modifiers such as public, private, and internal.
// Go uses the first letter of an identifier to control
// whether it is accessible from another package.
//
// ============================================================================

// ----------------------------------------------------------------------------
// 1. EXPORTED STRUCT
// ----------------------------------------------------------------------------

// Profile is an EXPORTED struct.
//
// Because Profile starts with a capital letter, other packages
// can create and use this struct.
//
// C# COMPARISON:
// Similar conceptually to:
// public class Profile
//
// Important:
// Go does not have traditional classes.
// We use structs to group related data.

type Profile struct {

	// EXPORTED FIELD
	// Capital O means another package can access this field.
	//
	// C# equivalent:
	// public string Owner { get; set; }

	Owner string

	// EXPORTED FIELD
	// Accessible outside the wallet package.
	//
	// C# equivalent:
	// public string City { get; set; }

	City string

	// EXPORTED FIELD
	// Accessible outside the wallet package.
	//
	// C# equivalent:
	// public bool Active { get; set; }

	Active bool

	// UNEXPORTED FIELD
	// Small i means this field is accessible only inside
	// the wallet package.
	//
	// Another package, such as main, cannot directly access it.
	//
	// C# COMPARISON:
	// Similar in purpose to hiding an implementation detail
	// behind a private field.
	//
	// Important difference:
	// Go applies this restriction at package level,
	// not at individual class level.

	internalID int
}

// ----------------------------------------------------------------------------
// 2. EXPORTED FUNCTION
// ----------------------------------------------------------------------------

// NewProfile is an EXPORTED function.
//
// Capital N means other packages can call this function.
//
// C# COMPARISON:
// Similar conceptually to a public method or factory method.
//
// Example from another package:
// wallet.NewProfile("Huzaifa", "Karachi")
//
// This function creates a Profile and returns it.

func NewProfile(owner string, city string) Profile {

	// Create a Profile struct and initialize its fields.
	//
	// Notice that we can initialize internalID here because
	// this function belongs to the wallet package.
	//
	// Even though internalID is unexported, code inside
	// its own package can access it.

	return Profile{
		Owner:      owner,
		City:       city,
		Active:     true,
		internalID: 101,
	}
}

// ----------------------------------------------------------------------------
// 3. UNEXPORTED FUNCTION
// ----------------------------------------------------------------------------

// getInternalID is an UNEXPORTED function.
//
// Small g means other packages cannot call it directly.
//
// It can only be called by code inside the wallet package.
//
// C# COMPARISON:
// Similar conceptually to a private helper method,
// but remember that Go restricts it at package level.

//func getInternalID() int {

//	return 101
//}

// ----------------------------------------------------------------------------
// 4. EXPORTED METHOD
// ----------------------------------------------------------------------------

// DisplayProfile is an EXPORTED method.
//
// Capital D means another package can call it.
//
// The receiver (p Profile) connects this method to the Profile struct.
//
// C# COMPARISON:
//
// C#:
// public void DisplayProfile()
// {
//     Console.WriteLine(Owner);
// }
//
// Go:
// func (p Profile) DisplayProfile()
//
// Go does not declare methods inside the struct.
// Instead, we declare them separately using a receiver.
//
// NOTE:
// This is a value receiver. It receives a copy of Profile.
// It is suitable here because we only display data.

func (p Profile) DisplayProfile() {

	fmt.Println("Owner:", p.Owner)
	fmt.Println("City:", p.City)
	fmt.Println("Active:", p.Active)

	// This method can access internalID because it belongs
	// to the same wallet package.

	fmt.Println("Internal ID:", p.internalID)
}

// ----------------------------------------------------------------------------
// 5. UNEXPORTED METHOD
// ----------------------------------------------------------------------------

// getOwner is an UNEXPORTED method.
//
// Small g means another package cannot call this method.
//
// It is available only inside the wallet package.
//
// C# COMPARISON:
// Similar in purpose to a private helper method.

func (p Profile) getOwner() string {

	return p.Owner
}

// ----------------------------------------------------------------------------
// 6. EXPORTED FUNCTION USING UNEXPORTED FUNCTION
// ----------------------------------------------------------------------------

// GetProfileInformation is EXPORTED.
//
// It can be called from another package.
//
// Internally, it calls getInternalID(), which is unexported.
//
// This is allowed because both functions belong to the wallet package.
//
// This demonstrates an important concept:
// An exported function can internally use unexported functions
// and fields to hide implementation details.

func GetProfileInformation() {

	id := getInternalID()

	fmt.Println("Profile Internal ID:", id)
}

// ============================================================================
// END OF PHASE 2 - EXPORTED VS UNEXPORTED IDENTIFIERS
// ============================================================================
