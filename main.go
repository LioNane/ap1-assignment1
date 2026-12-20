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
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", len(books), available, on_loan)

}

func main() {
	c := catalog.Catalog{}

	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	fmt.Printf("ADD %d %t\n", 42, c.Add(42, "Dune"))
	fmt.Printf("ADD %d %t\n", 7, c.Add(7, "Solaris"))
	fmt.Printf("ADD %d %t\n", 42, c.Add(42, "Other"))
	fmt.Printf("ADD %d %t\n", 0, c.Add(0, "Dune"))

	requests := []struct {
		id   int
		days int
	}{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}

	for _, r := range requests {
		fmt.Printf("BORROW %d %d %s\n", r.id, r.days, c.Borrow(r.id, r.days))
	}

	fmt.Printf("RETURN %d %s\n", 42, c.Return(42))

	for _, b := range c.Books() {
		fmt.Println(describe(&c, b.ID))
	}
}
