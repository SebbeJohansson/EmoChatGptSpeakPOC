package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
)

type EmoAutherizationHeaders struct {
	Authorization string `json:"Authorization,omitempty"`
	Secret        string `json:"Secret,omitempty"`
}
type ChatGptSpeakRequest struct {
	QueryText            string                  `json:"queryText"`
	LanguageCode         string                  `json:"languageCode"`
	FallbackResponse     string                  `json:"fallbackResponse,omitempty"`
	AutherizationHeaders EmoAutherizationHeaders `json:"authorizationHeaders,omitempty"`
}
type ChatGptSpeakResponse struct {
	StatusCode        int    `json:"statusCode"`
	StatusMessage     string `json:"statusMessage"`
	ResponseText      string `json:"responseText"`
	ResponseSpeechUrl string `json:"responseSpeechUrl"`
}

type EmoSpeechResponse struct {
	Code       int64  `json:"code"`
	Errmessage string `json:"errmessage"`
	Url        string `json:"url"`
}

func makeEmoSpeechRequest(text string, languageCode string, emoAuthorizationHeaders EmoAutherizationHeaders) EmoSpeechResponse {
	request, _ := http.NewRequest("GET", "https://api.living.ai/emo/speech/tts?q="+url.QueryEscape(text)+"&l="+url.QueryEscape(languageCode), nil)

	authorizationHeader := emoAuthorizationHeaders.Authorization
	if authorizationHeader != "" {
		request.Header.Add("Authorization", authorizationHeader)
	}

	secretHeader := emoAuthorizationHeaders.Secret
	if secretHeader != "" {
		request.Header.Add("Secret", secretHeader)
	}

	request.Header.Del("User-Agent")

	httpclient := &http.Client{}
	response, err := httpclient.Do(request)

	if err != nil {
		log.Fatalf("An Error Occured %v", err)
	}
	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	var emoSpeechResponse EmoSpeechResponse
	if err := json.Unmarshal([]byte(body), &emoSpeechResponse); err != nil {
		log.Printf("Error unmarshaling ChatGptSpeakServer response: %v\n", err)
		return EmoSpeechResponse{}
	}

	return emoSpeechResponse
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

		emoSpeechResponse := makeEmoSpeechRequest(chatGptSpeakRequest.QueryText, chatGptSpeakRequest.LanguageCode, chatGptSpeakRequest.AutherizationHeaders)
		if emoSpeechResponse.Code == 200 && emoSpeechResponse.Url != "" {
			log.Printf("Error in EmoSpeechResponse: Code %d, Errmessage: %s\n", emoSpeechResponse.Code, emoSpeechResponse.Errmessage)

			typedBody := ChatGptSpeakResponse{
				StatusCode:    500,
				StatusMessage: "Error generating speech: " + emoSpeechResponse.Errmessage,
			}

			body, _ := json.Marshal(typedBody)
			fmt.Println("Sending response: ", string(body))
			fmt.Fprint(w, string(body))
		}

		typedBody := ChatGptSpeakResponse{
			ResponseText:      "You said: " + chatGptSpeakRequest.QueryText + " and I respond with: " + chatGptSpeakRequest.FallbackResponse,
			ResponseSpeechUrl: emoSpeechResponse.Url,
			StatusCode:        200,
			StatusMessage:     "Success",
		}

		body, _ := json.Marshal(typedBody)
		fmt.Println("Sending response: ", string(body))
		fmt.Fprint(w, string(body))
	})

	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(*Port), nil))
}
