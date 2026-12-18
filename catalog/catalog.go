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
	// TODO: add private storage for ordered books and an ID index.
	books []Book
	byID  map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	// TODO: validate the record and add it once.
	if c.byID == nil {
		c.byID = make(map[int]int)
	}
	if _, exists := c.byID[id]; exists || id < 0 || title == "" {
		return false
	}
	b := Book{ID: id, Title: title, LoanDays: 30}
	c.byID[id] = len(c.books)
	c.books = append(c.books, b)
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	// TODO: find the ID using your index.
	i, ok := c.byID[id]
	if !ok {
		return Book{}, false
	}
	return c.books[i], true
}

func (c *Catalog) Books() []Book {
	// TODO: return an independent copy in arrival order.
	result := make([]Book, len(c.books))
	copy(result, c.books)

	return nil
}

func ValidPeriod(days int) bool {
	// TODO: check both limits.
	if days >= 1 && days <= 30 {
		return true
	}
	return false
}

func (c *Catalog) Borrow(id, days int) string {
	// TODO: check errors in the order given in the brief.
	return ""
}

func (c *Catalog) Return(id int) string {
	// TODO: update the book only on a successful return.
	return ""
}
