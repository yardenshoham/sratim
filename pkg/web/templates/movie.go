package templates

import (
	"fmt"
	"slices"

	"github.com/yardenshoham/sratim/pkg/models"
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func Movie(movie *models.Movie, selectedChains []string, selectedTheaters []string, clearPreferencesURL string) Node {
	// Group screenings by date
	screeningsByDate := make(map[string][]models.Screening)
	for _, screening := range movie.Screenings {
		dateStr := screening.Time.Format("2006-01-02")
		screeningsByDate[dateStr] = append(screeningsByDate[dateStr], screening)
	}
	// Get sorted dates
	dates := make([]string, 0, len(screeningsByDate))
	for date := range screeningsByDate {
		dates = append(dates, date)
	}
	slices.Sort(dates)
	// Get sorted chains screening the movie
	chains := make(map[string]struct{})
	for _, screening := range movie.Screenings {
		chains[screening.ChainName] = struct{}{}
	}
	sortedChains := make([]string, 0, len(chains))
	for chain := range chains {
		sortedChains = append(sortedChains, chain)
	}
	slices.Sort(sortedChains)
	// Get sorted theaters screening the movie
	theaters := make(map[string]struct{})
	for _, screening := range movie.Screenings {
		theaters[screening.Theater] = struct{}{}
	}
	sortedTheaters := make([]string, 0, len(theaters))
	for theater := range theaters {
		sortedTheaters = append(sortedTheaters, theater)
	}
	slices.Sort(sortedTheaters)
	return page(movie.Name, "תאריכים ושעות עבור "+movie.Name, []Node{
		// Hero section with movie image and title
		Div(Class("container-fluid"),
			Div(Class("row g-0"),
				If(movie.ImgURL != "",
					Div(Class("col-md-4 py-4"),
						Img(Class("img-fluid rounded shadow"), Src(movie.ImgURL), Alt(movie.Name), Style("max-height: 600px;")),
					),
				),
				Div(Class("col-md-8 d-flex align-items-center"),
					Div(Class("p-4"),
						H1(Class("display-4 fw-bold mb-4"), Text(movie.Name)),
						Hr(),
						If(len(movie.Screenings) > 0,
							Div(Class("mt-4"),
								H2(Class("h4 mb-3"), Text("הקרנות זמינות")),
								// Filter controls form
								Form(Class("mb-4"), Method("POST"),
									Div(Class("row g-3"),
										Div(Class("col-md-6"),
											Label(Class("form-label text-muted small"), Text("סינון לפי רשת קולנוע")),
											Select(Class("form-select bg-dark text-white border-secondary"), Multiple(), Name("chain"),
												Map(sortedChains, func(chain string) Node {
													isSelected := slices.Contains(selectedChains, chain)
													if isSelected {
														return Option(Value(chain), Selected(), Text(chain))
													}
													return Option(Value(chain), Text(chain))
												}),
											),
										),
										Div(Class("col-md-6"),
											Label(Class("form-label text-muted small"), Text("סינון לפי בית קולנוע")),
											Select(Class("form-select bg-dark text-white border-secondary"), Multiple(), Name("theater"),
												Map(sortedTheaters, func(theater string) Node {
													isSelected := slices.Contains(selectedTheaters, theater)
													if isSelected {
														return Option(Value(theater), Selected(), Text(theater))
													}
													return Option(Value(theater), Text(theater))
												}),
											),
										),
									),
									Div(Class("row mt-3"),
										Div(Class("col-12"),
											Button(Class("btn btn-primary me-2"), Type("submit"), Text("סנן")),
										),
									),
								),
								// Clear filter form
								Form(Class("mt-2"), Method("POST"), Action(clearPreferencesURL),
									Button(Class("btn btn-outline-secondary"), Type("submit"), Text("נקה סינון")),
								),
								// Screenings by date
								Map(dates, func(date string) Node {
									// Group screenings by cinema for this date
									screeningsByCinema := make(map[string][]models.Screening)
									for _, screening := range screeningsByDate[date] {
										// Filter by selected chains if any are selected
										if len(selectedChains) > 0 && !slices.Contains(selectedChains, screening.ChainName) {
											continue
										}
										// Filter by selected theaters if any are selected
										if len(selectedTheaters) > 0 && !slices.Contains(selectedTheaters, screening.Theater) {
											continue
										}
										cinema := fmt.Sprintf("%s %s", screening.ChainName, screening.Theater)
										screeningsByCinema[cinema] = append(screeningsByCinema[cinema], screening)
									}
									return Div(Class("mb-5"),
										H3(Class("h5 border-bottom pb-2 mb-3"),
											Time(
												DateTime(date),
												Text(date),
												// Use Alpine.js to format the date in Hebrew while preserving Locality of Behavior
												Attr("x-init", fmt.Sprintf("$el.innerText = Intl.DateTimeFormat('he-IL', {weekday: 'long', month: 'long', day: 'numeric'}).format(new Date('%s'))", date)),
											),
										),
										Div(Class("row g-3"),
											Map(sortedCinemas(screeningsByCinema), func(cinema string) Node {
												screenings := screeningsByCinema[cinema]
												return Div(Class("col-md-6 col-lg-4"),
													Div(Class("card h-100 shadow-sm"),
														Div(Class("card-header bg-primary text-white"),
															H5(Class("card-title mb-0"), Text(cinema)),
														),
														Div(Class("card-body"),
															Ul(Class("list-group list-group-flush"),
																Map(screenings, func(screening models.Screening) Node {
																	timeStr := screening.Time.Format("15:04")
																	return Li(Class("list-group-item d-flex align-items-center"),
																		Span(Class("me-2"), Text(timeStr)),
																		// Add badges for special features using standard Bootstrap classes
																		If(screening.IsVIP,
																			Span(Class("badge bg-primary text-dark me-1"), Text("VIP")),
																		),
																		If(screening.IsPrime,
																			Span(Class("badge bg-info text-dark me-1"), Text("PRIME")),
																		),
																		If(screening.Is3D,
																			Span(Class("badge bg-success me-1"), Text("3D")),
																		),
																	)
																}),
															),
														),
													),
												)
											}),
										),
									)
								}),
							),
						),
						// Separate If for the "no screenings" case
						If(len(movie.Screenings) == 0,
							Div(Class("alert alert-info"),
								H4(Class("alert-heading"), Text("אין הקרנות")),
								P(Class("mb-0"), Text("אין הקרנות זמינות כרגע לסרט זה.")),
							),
						),
					),
				),
			),
		),
	})
}
func sortedCinemas(screeningsByCinema map[string][]models.Screening) []string {
	cinemas := make([]string, 0, len(screeningsByCinema))
	for cinema := range screeningsByCinema {
		cinemas = append(cinemas, cinema)
	}
	slices.Sort(cinemas)
	return cinemas
}
