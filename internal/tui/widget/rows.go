package widget

// Cursor is a position in a sequence of items that may not fit on the screen. Some
// widgets put several items in each row.
type Cursor struct {
	Scroll
	position int
	columns  int
	// isFollowed brings the position into view the next time that it is drawn. The mouse
	// may leave it outside of the view.
	isFollowed bool
}

func (c *Cursor) Position() int { return c.position }

func (c *Cursor) MoveTo(position, total int) {
	c.position = max(0, min(position, total-1))
	c.isFollowed = true
}

func (c *Cursor) MoveBy(delta, total int) { c.MoveTo(c.position+delta, total) }

// MoveRows keeps the column, and stays where there is no such row.
func (c *Cursor) MoveRows(rows, total int) {
	columns := max(1, c.columns)
	last := (total - 1) / columns
	row := max(0, min(c.row()+rows, last))
	c.MoveTo(row*columns+c.position%columns, total)
}

func (c *Cursor) row() int { return c.position / max(1, c.columns) }

func (c *Cursor) isVisible() bool { return c.row() >= c.first && c.row() < c.End() }

// Show returns the rows that are visible, with the chosen item among them, for rows that are not
// in a widget.
func (c *Cursor) Show(total, visible, columns int) (first, end int) {
	c.fitColumns(total, visible, columns)
	return c.first, c.End()
}

// fitColumns is called for every drawing, because only then is the space known.
func (c *Cursor) fitColumns(total, visible, columns int) {
	c.isFollowed = c.isFollowed || c.isVisible()
	c.columns = columns
	c.position = max(0, min(c.position, total-1))
	c.Scroll.fit((total+columns-1)/columns, visible)
	if !c.isFollowed {
		return
	}
	c.isFollowed = false
	c.to(min(c.first, c.row()))
	c.to(max(c.first, c.row()-visible+1))
}
