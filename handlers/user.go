package handlers

import (
	"context"
	"log"
	"time"
	"os"
	"github.com/SnapURL/models"
	"github.com/SnapURL/utils"
	"github.com/aws/aws-lambda-go/events"
)

func HandleDeleteUser(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	authHeader := req.Headers["authorization"]
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	userId, err := utils.VerifyToken(authHeader,secretkey)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"UnAuthorized"}`}, nil
	}
	shortCode, _, err := models.ShowAllURL(int(userId))
	if err != nil {
		log.Printf("Unable To Delete Data From Redis %x", err.Error())
	}
	for i := range shortCode {
		if delErr := client.Del(ctx, shortCode[i]).Err(); delErr != nil {
			log.Printf("failed to invalidate cache for %s: %s", shortCode[i], delErr.Error())
		}
	}
	err = models.DeleteUser(int(userId))
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: 204,
		Body:       "",
	}, nil
}