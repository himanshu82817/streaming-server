package delivery

import (
	"log"
	"net/http"
)

// corsMiddleware is a wrapper function that adds CORS headers to every response.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser: "Allow any website to read these files"
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// If it's just a browser checking permissions (OPTIONS request), return OK
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Pass the request down to the actual file server
		next.ServeHTTP(w, r)
	})
}

// StartHTTPServer starts the web server to serve HLS chunks.
func StartHTTPServer(addr string, hlsDir string) error {
	// 1. Create a file server pointing to our specific directory (e.g., "./hls")
	fs := http.FileServer(http.Dir(hlsDir))

	// 2. Wrap the file server in our CORS middleware and attach it to the root path
	http.Handle("/", corsMiddleware(fs))

	log.Printf("Delivery: Serving HLS files from %s on %s\n", hlsDir, addr)
	
	// 3. Start listening (This will block forever until an error occurs)
	return http.ListenAndServe(addr, nil)
}