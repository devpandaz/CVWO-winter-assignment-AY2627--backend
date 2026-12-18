package api

import (
	"net/http"

	"github.com/go-chi/render"
)

// copied from go-chi/_examples
//
// ErrResponse renderer type for handling all sorts of errors.
//
// In the best case scenario, the excellent github.com/pkg/errors package
// helps reveal information on the error, setting it on Err, and in the Render()
// method, using it to set the application-specific error code in AppCode.
type ErrResponse struct {
	Err            error `json:"-"` // low-level runtime error
	HTTPStatusCode int   `json:"-"` // http response status code

	StatusText string `json:"status"`          // user-level status message
	AppCode    int64  `json:"code,omitempty"`  // application-specific error code
	ErrorText  string `json:"error,omitempty"` // application-level error message, for debugging
}

func (e *ErrResponse) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, e.HTTPStatusCode)
	return nil
}

func ErrInvalidRequest(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: 400,
		StatusText:     "Invalid request.",
		ErrorText:      err.Error(),
	}
}
func ErrRender(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: 422,
		StatusText:     "Error rendering response.",
		ErrorText:      err.Error(),
	}
}

var ErrConnectDatabase = &ErrResponse{HTTPStatusCode: 500, StatusText: "Error connecting to database"}

func ErrRetrieveDatabase(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: 500,
		StatusText:     "Error retrieving database.",
		ErrorText:      err.Error(),
	}
}

var ErrResourceNotFound = &ErrResponse{HTTPStatusCode: 404, StatusText: "Resource not found."}

func ErrRetrieveResource(err error) render.Renderer {
	return &ErrResponse{HTTPStatusCode: 500, StatusText: "Error retrieving resource."}
}

func ErrCreateResource(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: 500,
		StatusText:     "Error creating resource.",
		ErrorText:      err.Error(),
	}
}

func ErrUnauthorized(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: 401,
		StatusText:     "Unauthorized",
		ErrorText:      err.Error(),
	}
}

var ErrInternalServer = &ErrResponse{HTTPStatusCode: 500, StatusText: "An internal server error occured. Please try again later."}
