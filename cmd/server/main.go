package main //This file builds into a program you can run.

import ( //Standard library packages:
	"encoding/json" //encoding/json for JSON
	"log"           //log for printing
	"net/http"      //net/http for the web server
)

func main() {
	mux := http.NewServeMux()               //Creates a router, which decides which function handles which URL.
	mux.HandleFunc("GET /healthz", healthz) //"When a GET request for /healthz arrives, call the healthz function."

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux)) //Starts the server on port 8080 and gives every request to the router. It runs forever, until stopped.
}

func healthz(w http.ResponseWriter, r *http.Request) { //This function is called when a request for /healthz arrives.
	w.Header().Set("Content-Type", "application/json")           //Tells the client "this response is JSON."
	w.WriteHeader(http.StatusOK)                                 //Sends status code 200.
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"}) //Converts the Go map into JSON and writes it as the response body.
}
