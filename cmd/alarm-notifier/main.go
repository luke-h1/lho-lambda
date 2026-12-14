package main

import (
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/luke-h1/lho-lambda/internal/alarmnotifier"
	"github.com/luke-h1/lho-lambda/internal/config"
)

func main() {
	handler, err := alarmnotifier.NewDefaultHandler(config.FromEnvironment(os.Getenv))
	if err != nil {
		log.Fatal(err)
	}
	lambda.Start(handler.Handle)
}
