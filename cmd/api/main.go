package main

import (
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/luke-h1/lho-lambda/internal/api"
	"github.com/luke-h1/lho-lambda/internal/config"
)

func main() {
	handler, err := api.NewDefaultHandler(config.FromEnvironment(os.Getenv))
	if err != nil {
		log.Fatal(err)
	}
	lambda.Start(handler.Handle)
}
