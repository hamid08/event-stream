package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {

	http.HandleFunc("/", home)
	http.HandleFunc("/events", events)
	fmt.Println("Application runing on 9090!")
	http.ListenAndServe(":9090", nil)
}

func events(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "text/event-stream")

	tokens := []string{
		"this",
		"is",
		"a",
		"live",
		"event",
		"test",
		"from",
		"dgd",
		"warsaw",
		"2026",
	}

	for _, token := range tokens {
		content := fmt.Sprintf("data: %s\n\n", string(token))
		w.Write([]byte(content))
		w.(http.Flusher).Flush()

		// intentional wait
		time.Sleep(time.Millisecond * 420)
	}
}

func home(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}
