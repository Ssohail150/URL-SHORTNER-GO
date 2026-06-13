package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"url-shortner/services"
)

type URLController struct {
	URLService   *services.URLService
	ClickService *services.ClickService
}

func NewURLController(
	urlService *services.URLService,
	clickService *services.ClickService,
) *URLController {

	return &URLController{
		URLService:   urlService,
		ClickService: clickService,
	}
}

func (c *URLController) CreateURL(
	w http.ResponseWriter,
	r *http.Request,
) {

	var body struct {
		URL string `json:"url"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	code, err := c.URLService.CreateShortURL(body.URL)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		map[string]string{
			"short_url": "http://localhost:8080/" + code,
		},
	)
}

func (c *URLController) RedirectURL(
	w http.ResponseWriter,
	r *http.Request,
) {

	code := chi.URLParam(r, "code")

	originalURL, err :=
		c.URLService.GetOriginalURL(code)

	if err != nil {
		http.NotFound(w, r)
		return
	}

	ip := r.RemoteAddr

	userAgent := r.UserAgent()

	_ = c.ClickService.TrackClick(
		code,
		ip,
		userAgent,
	)

	_ = c.URLService.IncrementClicks(
		code,
	)

	http.Redirect(
		w,
		r,
		originalURL,
		http.StatusFound,
	)
}

func (c *URLController) GetRecentURLs(
	w http.ResponseWriter,
	r *http.Request,
) {

	urls, err :=
		c.URLService.GetRecentURLs()

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		urls,
	)
}
