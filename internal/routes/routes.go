package routes

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/topics"
	"github.com/go-chi/chi/v5"
)

func GetRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Route("/topics", func(r chi.Router) {
			r.Get("/", topics.HandleList)
			r.Post("/new", topics.HandleCreate) // POST /topics/new

			// r.Get("/search", SearchTopics) // GET /topics/search

			// r.Route("/{TopicName}", func(r chi.Router) {
			// 	r.Use(TopicCtx)            // Load the *Topic on the request context
			// 	r.Get("/", GetTopic)       // GET /topics/123
			// 	r.Put("/", UpdateTopic)    // PUT /topics/123
			// 	r.Delete("/", DeleteTopic) // DELETE /topics/123
		})
	}
}
