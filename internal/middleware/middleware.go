package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

// Chain composes middlewares into a group and executes them from let to right.
//
// CHain(a, b, c)(h) executes: a -> b -> c -> h
func Chain(m ...Middleware) Middleware {
	return func(h http.Handler) http.Handler {
		for i := len(m) - 1; i >= 0; i-- {
			h = m[i](h)
		}

		return h
	}
}
