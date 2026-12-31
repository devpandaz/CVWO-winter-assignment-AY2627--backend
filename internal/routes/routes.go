package routes

import (
	"log"
	"os"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/auth"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/comments"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/posts"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/topic_moderators"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/joho/godotenv"
)

var tokenAuth *jwtauth.JWTAuth

func init() {
	if err := godotenv.Load(".env"); err != nil {
		// load environment variables from .env file
		log.Fatalln(err)
	}
	tokenAuth = jwtauth.New("HS256", []byte(os.Getenv("ACCESS_TOKEN_SECRET")), nil)
}

func SetUpRoutes(r chi.Router) {

	// Public routes
	r.Group(func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/sign-up", auth.HandleSignUp)
			r.Post("/sign-in", auth.HandleSignIn)
			r.Get("/refresh-access-token", auth.HandleRefreshAccessToken)
			r.Post("/sign-out", auth.HandleSignOut)
		})
	})

	// Protected routes
	r.Group(func(r chi.Router) {

		// Seek, verify and validate JWT tokens
		r.Use(jwtauth.Verifier(tokenAuth))

		// Handle valid / invalid tokens.
		r.Use(jwtauth.Authenticator(tokenAuth))

		r.Route("/topics", func(r chi.Router) {
			r.Get("/", topics.HandleList)
			r.Post("/new", topics.HandleCreate) // POST /topics/new

			// r.Get("/search", SearchTopics) // GET /topics/search

			r.Route("/{topicName}", func(r chi.Router) {
				r.Use(TopicCtx) // Load the *Topic on the request context
				r.Get("/", topics.HandleGet)
				r.Post("/edit", topics.HandleEdit)
				r.Post("/delete", topics.HandleDelete)
				// r.Post("/toggle-follow", topics.HandleToggleFollow)
				r.Route("/moderators", func(r chi.Router) {
					r.Get("/", topic_moderators.HandleList)
					r.Post("/new", topic_moderators.HandleCreate)
					r.Post("/edit", topic_moderators.HandleEdit)
					r.Post("/delete", topic_moderators.HandleDelete)
				})
				r.Route("/posts", func(r chi.Router) {
					r.Get("/", posts.HandleList)
					r.Post("/new", posts.HandleCreate)
					r.Route("/{postID}", func(r chi.Router) {
						r.Use(PostCtx) // Load the *Post on the request context
						r.Get("/", posts.HandleGet)
						r.Post("/edit", posts.HandleEdit)
						r.Post("/delete", posts.HandleDelete)
						r.Post("/upvote", posts.HandleUpvote)
						r.Post("/downvote", posts.HandleDownvote)
						r.Post("/remove-upvote", posts.HandleRemoveUpvote)
						r.Post("/remove-downvote", posts.HandleRemoveDownvote)
						r.Route("/comments", func(r chi.Router) {
							r.Get("/", comments.HandleList)
							r.Post("/new", comments.HandleCreate)
							r.Route("/{commentID}", func(r chi.Router) {
								r.Use(CommentCtx) // Load the *Comment on the request context
								r.Post("/edit", comments.HandleEdit)
								r.Post("/delete", comments.HandleDelete)
								r.Post("/upvote", comments.HandleUpvote)
								r.Post("/downvote", comments.HandleDownvote)
								r.Post("/remove-upvote", comments.HandleRemoveUpvote)
								r.Post("/remove-downvote", comments.HandleRemoveDownvote)
							})
						})
					})
				})
			})
		})

		r.Route("/user", func(r chi.Router) {
			r.Route("/{userName}", func(r chi.Router) {
				r.Use(UserCtx) // Load the *User on the request context
				r.Get("/", user.HandleGet)
				r.Get("/posts", user.HandleListPosts)
				r.Get("/comments", user.HandleListComments)
				r.Get("/upvoted-posts", user.HandleListUpvotedPosts)
				r.Get("/downvoted-posts", user.HandleListDownvotedPosts)
				r.Get("/upvoted-comments", user.HandleListUpvotedComments)
				r.Get("/downvoted-comments", user.HandleListDownvotedComments)
				r.Get("/moderating-topics", user.HandleListModeratingTopics)
			})
		})

		r.Post("/auth/change-password", auth.HandleChangePassword) // for change password AFTER user is authenticated
		r.Post("/auth/change-username", auth.HandleChangeUsername) // for change password AFTER user is authenticated
		r.Post("/auth/delete-account", auth.HandleDeleteAccount)   // for change password AFTER user is authenticated
	})
}
