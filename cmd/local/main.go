package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/api"
	"github.com/luke-h1/lho-lambda/internal/config"
)

func main() {
	handler, err := api.NewDefaultHandler(config.FromEnvironment(os.Getenv))
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("POST /invoke", func(w http.ResponseWriter, r *http.Request) {
		var request events.APIGatewayV2HTTPRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		response, err := handler.Handle(r.Context(), request)
		if err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		for key, value := range response.Headers {
			w.Header().Set(key, value)
		}
		w.WriteHeader(response.StatusCode)
		_, _ = w.Write([]byte(response.Body))
	})

	log.Print("Listening on http://localhost:7000/invoke")
	log.Fatal(http.ListenAndServe("localhost:7000", nil))
}
