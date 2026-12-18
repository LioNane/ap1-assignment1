package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	// TODO: use only the interface. Return one line without a trailing newline.
	if b, ok := f.Lookup(id); ok {
		return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
	}
	return fmt.Sprintf("%d MISSING", id)
}

func printSummary(c *catalog.Catalog) {
	// TODO: compute the totals from the current books.
}

func main() {
	// TODO: register two deferred calls and run the sequence in the brief.
	// Add the fmt import when you start printing.
}
