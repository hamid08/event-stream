package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {

	http.HandleFunc("/", home)
	http.HandleFunc("/events", events)
	fmt.Println("Application running on http://localhost:9090")
	if err := http.ListenAndServe(":9090", nil); err != nil && err != http.ErrServerClosed {
		fmt.Errorf("Server error: %v", err)
	}

}

func events(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "text/event-stream")

	tokens := []string{
		"hello", "from", "the", "future", "live", "streaming", "demo", "go", "sse", "warsaw2026",
	}

	for _, token := range tokens {
		content := fmt.Sprintf("data: %s\n\n", string(token))
		w.Write([]byte(content))
		w.(http.Flusher).Flush()

		time.Sleep(time.Millisecond * 420)
	}
}

func home(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}
