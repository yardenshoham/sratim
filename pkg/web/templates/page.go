package templates

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

func page(title, description string, body []Node) Node {
	header := Nav(Class("navbar navbar-expand-lg navbar-dark bg-primary mb-4"),
		Div(Class("container"),
			A(Class("navbar-brand fs-3 fw-bold"), Href("/"), Text("סרטים")),
			Button(Class("navbar-toggler"), Type("button"),
				Data("bs-toggle", "collapse"), Data("bs-target", "#navbarNav"),
				Span(Class("navbar-toggler-icon")),
			),
			Div(Class("collapse navbar-collapse"), ID("navbarNav"),
				Ul(Class("navbar-nav me-auto mb-2 mb-lg-0"),
					Li(Class("nav-item"),
						A(Class("nav-link active"), Href("/"), Text("דף הבית")),
					),
				),
			),
		),
	)
	headerWithBody := append([]Node{header}, body...)

	return HTML5(HTML5Props{
		Title:       title,
		Description: description,
		Language:    "he",
		Head: []Node{
			Link(
				Href("https://cdn.jsdelivr.net/npm/bootstrap@5.3.5/dist/css/bootstrap.min.css"),
				Rel("stylesheet"),
				Integrity("sha384-SgOJa3DmI69IUzQ2PVdRZhwQ+dy64/BUtbMJw1MZ8t5HZApcHrRKUc4W0kG879m7"),
				CrossOrigin("anonymous"),
			),
			Script(Defer(), Src("https://cdn.jsdelivr.net/npm/alpinejs@3.14.8/dist/cdn.min.js")),
		},
		Body: append(headerWithBody, Script(
			Src("https://cdn.jsdelivr.net/npm/bootstrap@5.3.5/dist/js/bootstrap.bundle.min.js"),
			Integrity("sha384-k6d4wzSIapyDyv1kpU366/PK5hCdSbCRGRCMv+eplOQJWyd1fbcAu9OCUj5zNLiq"),
			CrossOrigin("anonymous"),
		)),
		HTMLAttrs: []Node{
			Dir("rtl"),
			Data("bs-theme", "dark"),
		},
	})
}
