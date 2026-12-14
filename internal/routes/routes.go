package routes

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/topics"
	"github.com/go-chi/chi/v5"
)

func GetRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		// r.Get("/users", func(w http.ResponseWriter, req *http.Request) {
		// 	response, _ := users.HandleList(w, req)

		// 	w.Header().Set("Content-Type", "application/json")
		// 	json.NewEncoder(w).Encode(response)
		// })
		// r.Get("/topics", func(w http.ResponseWriter, req *http.Request) {
		// 	response, _ := topics.HandleList(w, req)

		// 	w.Header().Set("Content-Type", "application/json")
		// 	json.NewEncoder(w).Encode(response)
		// })

		r.Route("/topics", func(r chi.Router) {
			r.Get("/", topics.HandleList)
			r.Post("/new", CreateTopic) // POST /Topics
			// r.Get("/search", SearchTopics) // GET /Topics/search

			// r.Route("/{TopicID}", func(r chi.Router) {
			// 	r.Use(TopicCtx)            // Load the *Topic on the request context
			// 	r.Get("/", GetTopic)       // GET /Topics/123
			// 	r.Put("/", UpdateTopic)    // PUT /Topics/123
			// 	r.Delete("/", DeleteTopic) // DELETE /Topics/123
		})
	}
}
