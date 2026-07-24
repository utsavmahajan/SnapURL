package handlers

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/events"
)

func corsHeaders() map[string]string {
	return map[string]string{
		"Content-Type":                "application/json",
		"Access-Control-Allow-Origin": "http://0.0.0.0:5500",
	}
}

func Handler(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	log.Println("Handler started")
	log.Println("Method:", req.RequestContext.HTTP.Method)
	log.Println("Path:", req.RawPath)
	switch req.RequestContext.HTTP.Method {
	case "GET":
		return handleGet(req)
	case "POST":
		return handlePost(req)
	case "PUT":
		return handlePut()
	case "DELETE":
		return handleDelete(req)
	case "OPTIONS":
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 204,
			Headers:    corsHeaders()}, nil
	default:
		return events.APIGatewayV2HTTPResponse{StatusCode: 405, Body: `{"error":"method not allowed"}`}, nil
	}
}

func handleGet(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	switch req.RawPath {
	case "/links":
		return HandleGetLinks(req)
	default:
		return HandleReRoute(req)
	}
}

func handlePost(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	log.Println("Entered handlePost")
	log.Println("RawPath:", req.RawPath)
	switch req.RawPath {
	case "/login":
		return HandleLogin(req)
	case "/signup":
		return HandleSignUp(req)
	case "/email-verification":
		return SignUpEmailVerification(req)
	case "/links":
		return HandleCreateLink(req)
	case "/reset-password":
		return HandleResetPassword(req)
	case "/reset-password/verify":
		return HandleEmailverifyForPass(req)
	default:
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"not found"}`}, nil
	}
}

func handleDelete(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	switch {
	case req.RawPath == "/account":
		log.Println("req.RawPath == /account This Case was Executed")
		return HandleDeleteUser(req)

	case req.RawPath != "":
		log.Println("req.RawPath != This Case Was Executed")
		return HandleDeleteSc(req)

	default:
		log.Println("Bothe Case Failed")
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 404,
			Body:       `{"error":"not found"}`,
		}, nil
	}
}

func handlePut() (events.APIGatewayV2HTTPResponse, error) {
	return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"not found"}`}, nil
}
