package routes

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/auth"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/topics"
	"github.com/go-chi/chi/v5"
)

func SetUpRoutes(r chi.Router) {

	// Public routes
	r.Group(func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/sign-up", auth.HandleSignUp)
			r.Post("/sign-in", auth.HandleSignIn)
			// r.Post("/sign-in/email", func(w http.ResponseWriter, r *http.Request) {

			// })

		})
	})

	// Protected routes
	r.Group(func(r chi.Router) {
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
	})
}
