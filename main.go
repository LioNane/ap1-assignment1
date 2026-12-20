package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	if b, ok := f.Lookup(id); ok {
		if b.LoanDays == 0 {
			return fmt.Sprintf("%d %s AVAILABLE", b.ID, b.Title)
		}
		return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
	}
	return fmt.Sprintf("%d MISSING", id)
}

func printSummary(c *catalog.Catalog) {
	books := c.Books()
	available, on_loan := 0, 0
	for _, b := range books {
		if b.LoanDays == 0 {
			available += 1
		}
		if b.LoanDays > 0 {
			on_loan += 1
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d", len(books), available, on_loan)

}

func main() {
	// TODO: register two deferred calls and run the sequence in the brief.
	// Add the fmt import when you start printing.

}
