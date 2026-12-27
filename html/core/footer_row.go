package core

import "io"
import "time"

// FooterRow appears on all pages at the bottom.
type FooterRow struct{}

func NewFooterRow() *FooterRow {
	return &FooterRow{}
}

func (c *FooterRow) WriteHTMLTo(w io.Writer) (int64, error) {
	link := NewLink(
		NewText("github.com/elliotchance/gedcom"),
		"https://github.com/elliotchance/gedcom",
	)

  curTime := time.Now()
  layout := "Jan 2, 2006, 3.04 pm"
	content := NewComponents(
		NewText("Generated with "),
		link,
    NewText(" on "),
    NewText(curTime.Format(layout)),
	)

	link2 := NewLink(
		NewText("Arul Selvan"),
		"https://github.com/aselvan",
	)

  content2 := NewComponents(
    NewText(" mobile-friendly modificaion by "),
    link2,
  )


	return NewComponents(
		NewHorizontalRuleRow(),
		NewRow(NewColumn(EntireRow, NewDiv("text-center", content))),
		NewRow(NewColumn(EntireRow, NewDiv("text-center", content2))),
		NewSpace(),
	).WriteHTMLTo(w)
}
