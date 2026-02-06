package main

import (
	"fmt"
	"net/http"

	"github.com/m-arshad-dev/rate-limiter/middleware"
	limiter "github.com/m-arshad-dev/rate-limiter/ratelimiter"
)

func helloHandler(rw http.ResponseWriter, r *http.Request) {
	rw.Write([]byte("Hello, you are not rate limited (yet)!"))
}

func main() {
	rl := limiter.NewRateLimiter(10, 1)

	rateLimited := middleware.RateLimiterMiddleware(rl)

	http.HandleFunc("/", rateLimited(helloHandler))

	fmt.Println("Rate limiter running on :8080")
	http.ListenAndServe(":8080", nil)
}
