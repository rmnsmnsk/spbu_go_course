package httphandler

import (
	"embed"
	"errors"
	"html/template"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"movie-service/internal/domain"
	"movie-service/internal/usecase"
)

type Handler struct {
	service   usecase.MovieUseCase
	templates *template.Template
}

//go:embed templates/*.html
var templateFiles embed.FS

func New(service usecase.MovieUseCase) http.Handler {
	h := &Handler{
		service:   service,
		templates: template.Must(template.ParseFS(templateFiles, "templates/*.html")),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.searchForm)
	mux.HandleFunc("GET /results", h.searchResults)
	mux.HandleFunc("GET /load-movies", h.loadMovies)
	mux.HandleFunc("GET /last-movie", h.lastMovie)
	mux.HandleFunc("GET /search", h.searchMovies)
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /swagger/openapi.yaml", serveOpenAPI)
	mux.Handle("/swagger/", httpSwagger.Handler(httpSwagger.URL("/swagger/openapi.yaml")))
	return mux
}

type searchPageData struct {
	Query  string
	Movies []movieResponse
	Error  string
}

func (h *Handler) searchForm(w http.ResponseWriter, _ *http.Request) {
	h.renderHTML(w, http.StatusOK, "search.html", searchPageData{})
}

func (h *Handler) searchResults(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	movies, err := h.service.SearchMovies(r.Context(), query)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, domain.ErrInvalidQuery) {
			status = http.StatusBadRequest
		}
		h.renderHTML(w, status, "results.html", searchPageData{Query: query, Error: err.Error()})
		return
	}

	h.renderHTML(w, http.StatusOK, "results.html", searchPageData{
		Query:  query,
		Movies: toMoviesResponse(movies),
	})
}

func (h *Handler) renderHTML(w http.ResponseWriter, status int, name string, data searchPageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = h.templates.ExecuteTemplate(w, name, data)
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) loadMovies(w http.ResponseWriter, r *http.Request) {
	from, err := requiredPositiveInt64(r, "from")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	to, err := requiredPositiveInt64(r, "to")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.service.LoadMovies(r.Context(), from, to)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response := toLoadMoviesResponse(result)
	if len(response.Errors) == 0 {
		writeJSON(w, http.StatusOK, response.Movies)
		return
	}
	writeJSON(w, http.StatusMultiStatus, response)
}

func (h *Handler) lastMovie(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetLastMovie(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMovieResponse(result))
}

func (h *Handler) searchMovies(w http.ResponseWriter, r *http.Request) {
	movies, err := h.service.SearchMovies(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toMoviesResponse(movies))
}
