package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	books []Book
	index map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	if id < 0 || title == "" {
		return false
	}

	if c.index == nil {
		c.index = make(map[int]int)
	}
	if _, exists := c.index[id]; exists || id < 0 || title == "" {
		return false
	}
	b := Book{ID: id, Title: title}
	c.index[id] = len(c.books)
	c.books = append(c.books, b)
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	i, ok := c.index[id]
	if !ok {
		return Book{}, false
	}
	return c.books[i], true
}

func (c *Catalog) Books() []Book {
	result := make([]Book, len(c.books))
	copy(result, c.books)

	return result
}

func ValidPeriod(days int) bool {
	if days >= 1 && days <= 30 {
		return true
	}
	return false
}

func (c *Catalog) Borrow(id, days int) string {
	idx, exists := c.index[id]

	if !exists {
		return "MISSING"
	}
	if !ValidPeriod(days) {
		return "INVALID_DAYS"
	}
	if ValidPeriod(c.books[idx].LoanDays) {
		return "ON_LOAN"
	}

	c.books[idx].LoanDays = days
	return "OK"
}

func (c *Catalog) Return(id int) string {
	idx, exists := c.index[id]

	if !exists {
		return "MISSING"
	}
	if c.books[idx].LoanDays == 0 {
		return "AVAILABLE"
	}

	c.books[idx].LoanDays = 0
	return "OK"
}
