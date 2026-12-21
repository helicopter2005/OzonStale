package bootstrap

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func InitRouter(gateway http.Handler, swaggerPaths []string) (http.Handler, error) {
	spec, err := buildSwagger(swaggerPaths)
	if err != nil {
		return nil, err
	}
	r := chi.NewRouter()

	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(spec)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	r.Mount("/", gateway)

	return r, nil
}
