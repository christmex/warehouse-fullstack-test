package router

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/logique/warehouse/internal/handler"
	mw "github.com/logique/warehouse/internal/middleware"
	"github.com/logique/warehouse/internal/response"
)

func New(log *slog.Logger, items *handler.ItemHandler, stocks *handler.StockHandler, locations *handler.LocationHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(mw.Recoverer(log))
	r.Use(mw.RequestLogger(log))
	r.Use(mw.CORS)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.OK(w, "ok", map[string]string{"status": "healthy"})
	})

	// Serve raw OpenAPI spec and a tiny Swagger-UI page.
	r.Get("/docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./docs/openapi.yaml")
	})
	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(swaggerHTML)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/items", func(r chi.Router) {
			r.Post("/", items.Create)
			r.Get("/", items.List)
			r.Get("/{id}", items.Get)
			r.Put("/{id}", items.Update)
			r.Delete("/{id}", items.Delete)
		})
		r.Route("/stock", func(r chi.Router) {
			r.Post("/receive", stocks.Receive)
			r.Get("/{item_id}", stocks.ListByItem)
		})
		r.Get("/locations", locations.List)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "route not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	return r
}

var swaggerHTML = []byte(`<!DOCTYPE html>
<html>
<head>
  <title>Warehouse API Docs</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => SwaggerUIBundle({
      url: '/docs/openapi.yaml',
      dom_id: '#swagger-ui',
    });
  </script>
</body>
</html>`)
