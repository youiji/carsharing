package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"carsharing/internal/util"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		out := &statusWriter{ResponseWriter: w}

		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(http.ErrAbortHandler)
			}

			log.Printf("паника в HTTP-обработчике %s %s: %v\n%s",
				r.Method, r.URL.Path, v, debug.Stack())

			if out.status != 0 {
				panic(http.ErrAbortHandler)
			}
			util.WriteError(out, r, util.ErrInternal)
		}()

		next.ServeHTTP(out, r)
	})
}
