package handlers

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	bloomfilter "github.com/SnapURL/BloomFilter"
	"github.com/SnapURL/models"
	db "github.com/SnapURL/models"
	"github.com/SnapURL/utils"
	"github.com/aws/aws-lambda-go/events"
)

func HandleReRoute(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	shortcode := strings.TrimPrefix(req.RawPath, "/")
	if shortcode == "" {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"missing shortcode"}`}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if !bloomfilter.BloomCheck(shortcode, 7) {
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Website Not Found"}`}, nil
	}
	FullURL, Rediserr := client.Get(ctx, shortcode).Result()
	if Rediserr == nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 302, Headers: map[string]string{"Location": FullURL}}, nil
	}
	FullURL, err := db.GetURL(shortcode)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	if setErr := client.Set(ctx, shortcode, FullURL, 24*time.Hour).Err(); setErr != nil {
		log.Printf("failed to set value in redis: %s\n", setErr.Error())
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: 302, Headers: map[string]string{"Location": FullURL}}, nil
}

func HandleGetLinks(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	authHeader := req.Headers["authorization"]
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	userId, err := utils.VerifyToken(authHeader,secretkey)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"UnAuthorized"}`}, nil
	}
	ShortCode, FullURL, err := models.ShowAllURL(int(userId))
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	responseBody := map[string]string{}
	for i := range len(ShortCode) {
		responseBody[ShortCode[i]] = FullURL[i]
	}
	bodyBytes, err := json.Marshal(responseBody)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: 201,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(bodyBytes),
	}, nil
}

func HandleDeleteSc(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	authHeader := req.Headers["authorization"]
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	userid, err := utils.VerifyToken(authHeader,secretkey)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"UnAuthorized"}`}, nil
	}
	shortCode := strings.TrimPrefix(req.RawPath, "/links/")
	log.Println(shortCode)
	if delErr := client.Del(ctx, shortCode).Err(); delErr != nil {
		log.Printf("failed to invalidate cache for %s: %s", shortCode, delErr.Error())
	}
	err = models.DeleteBySC(shortCode,int(userid))
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: 200, Body: ""}, nil
}

func HandleCreateLink(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	authHeader := req.Headers["authorization"]
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	userID, err := utils.VerifyToken(authHeader,secretkey)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"UnAuthorized"}`}, nil
	}
	var url GetURL
	if err := json.Unmarshal([]byte(req.Body), &url); err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"bad request body"}`}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	shortCode, err := models.InsertRow(url.Url, int(userID))
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	if err := client.Set(ctx, shortCode, url.Url, 24*time.Hour).Err(); err != nil {
		log.Printf("failed to set value in redis: %s\n", err.Error())
	}
	berr := bloomfilter.BloomInsert(shortCode, 7)
	if berr != nil {
		log.Printf("Failed To Set Value in BloomFilter %x", berr.Error())
	}
	baseURL := os.Getenv("BASE_URL")
	responseBody := map[string]string{
		"short_code": shortCode,
		"short_url":  baseURL + "/" + shortCode,
		"long_url":   url.Url,
	}
	bodyBytes, err := json.Marshal(responseBody)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: 201,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(bodyBytes),
	}, nil
}
