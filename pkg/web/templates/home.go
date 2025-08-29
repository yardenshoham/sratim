package templates

import (
	"encoding/base64"
	"fmt"

	"github.com/yardenshoham/sratim/pkg/models"
	"github.com/yardenshoham/sratim/pkg/web/utils"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func Home(movies []models.Movie, selectedChains []string, selectedTheaters []string) Node {
	return page("סרטים", "תאריכים ושעות הקרנות סרטים בישראל", []Node{
		// Movies Grid - directly showing the movies without additional headers
		Div(Class("container text-center mb-5"),
			Div(Class("row row-cols-2 row-cols-md-4 row-cols-lg-6 g-3"),
				Map(movies, func(movie models.Movie) Node {
					// Build URL with preferences as query parameters
					movieURL := fmt.Sprintf("/movies/%s", base64.URLEncoding.EncodeToString([]byte(movie.Name)))
					movieURL += utils.BuildQueryParams(selectedChains, selectedTheaters)

					return A(
						Class("col mb-3 d-flex align-items-stretch"),
						Href(movieURL),
						Div(
							Class("card h-100 shadow-sm"),
							Div(
								Class("card-body"),
								H5(Class("card-title"), Text(movie.Name)),
							),
							If(movie.ImgURL != "",
								Img(Class("card-img-bottom"), Src(movie.ImgURL)),
							),
						),
					)
				}),
			),
		),
	})
}
