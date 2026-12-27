package core

import (
	"io"
)
import "time"


// Page is the entire page wrapped that provides the HTML head and body.
type Page struct {
	title             string
	body              Component
	googleAnalyticsID string
}

func NewPage(title string, body Component, googleAnalyticsID string) *Page {
	return &Page{
		title:             title,
		body:              body,
		googleAnalyticsID: googleAnalyticsID,
	}
}

func (c *Page) WriteHTMLTo(w io.Writer) (int64, error) {
	googleAnalytics := NewGoogleAnalytics(c.googleAnalyticsID)
	footer := NewFooterRow()
	title := NewTag("title", nil, NewText(c.title))

  layout := "Jan 2, 2006"
  curTime := time.Now()
  timeSt := curTime.Format(layout)

  // make all html files mobile friendly
	n := appendString(w, `<html><head><meta charset="UTF-8"> <meta name="viewport" content="width=device-width, initial-scale=1">`)

	n += appendComponent(w, googleAnalytics)
	n += appendComponent(w, title)
	n += appendString(w, `<link href="https://stackpath.bootstrapcdn.com/bootstrap/4.1.1/css/bootstrap.min.css" rel="stylesheet">
		<link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/octicons/4.4.0/font/octicons.css"/>
		<script src="https://ajax.googleapis.com/ajax/libs/jquery/3.3.1/jquery.min.js"></script>
		<script src="https://stackpath.bootstrapcdn.com/bootstrap/4.1.1/js/bootstrap.min.js"></script>
	</head>
	<body>

<div style="display: flex; align-items: center; gap: 20px; padding-left: 20px;">

    <a href="https://selvans.net">
        <img src="https://selvans.net/images/selvans_logo_200x200.png"
             alt="Selvans.net"
             width="100"
             height="100"
             style="border: none;">
    </a>

    <div>
        <h2 style="color: #800020; font-weight: bold; margin: 0;">
            Selvan's Family Tree
        </h2>

        <p style="color: #666666; font-size: 13px; margin: 6px 0 0;">
            Generated with <a href="https://en.wikipedia.org/wiki/GEDCOM">GEDCOM</a> data on ` + timeSt + `
        </p>
    </div>
</div> <div class="container">`)
  

	n += appendComponent(w, c.body)
	n += appendComponent(w, footer)
	n += appendString(w, `</div></body></html>`)

	return n, nil
}
