package main

import (
	"log"
	db "github.com/SnapURL/DB"
	"github.com/SnapURL/handlers"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	if err := db.CreateTableAuth(); err != nil {
		log.Fatal(err)
	}
	if err := db.CreateTable(); err != nil {
		log.Fatal(err)
	}
	lambda.Start(handlers.Handler)
}
