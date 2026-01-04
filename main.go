package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
)

type ChatGptSpeakRequest struct {
	QueryText        string  `json:"queryText"`
	LanguageCode     string  `json:"languageCode"`
	FallbackResponse *string `json:"fallbackResponse,omitempty"`
}
type ChatGptSpeakResponse struct {
	ResponseText string `json:"responseText"`
}

func main() {
	Port := flag.Int("port", 8085, "Port to run the server on")
	flag.Parse()

	fmt.Println("Opening app on port:", *Port)
	// handle time requests
	http.HandleFunc("/speak", func(w http.ResponseWriter, r *http.Request) {
		requestBody, _ := io.ReadAll(r.Body)
		fmt.Println("Received request: ", string(requestBody))

		var chatGptSpeakRequest ChatGptSpeakRequest
		json.Unmarshal(requestBody, &chatGptSpeakRequest)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)

		typedBody := ChatGptSpeakResponse{
			ResponseText: "You said: " + chatGptSpeakRequest.QueryText + " and I respond with: " + *chatGptSpeakRequest.FallbackResponse,
		}

		body, _ := json.Marshal(typedBody)
		fmt.Println("Sending response: ", string(body))
		fmt.Fprint(w, string(body))
	})

	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(*Port), nil))
}
