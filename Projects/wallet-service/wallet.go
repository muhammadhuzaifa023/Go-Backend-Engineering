package main

// Wallet represents a user's wallet information.
// We are keeping this struct in a separate Go file.
type Wallet struct {
	Owner   string
	Balance float64
	Active  bool
}
