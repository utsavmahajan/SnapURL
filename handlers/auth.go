package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/mail"
	"strings"
	"time"
	"os"
	Redis "github.com/SnapURL/DB"
	email "github.com/SnapURL/mail"
	"github.com/SnapURL/models"
	"github.com/SnapURL/utils"
	"github.com/aws/aws-lambda-go/events"
)

func IsValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	_, err := mail.ParseAddress(email)
	return err == nil
}

var client = Redis.GetRedisClient()

func HandleLogin(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var creds LoginReq
	if err := json.Unmarshal([]byte(req.Body), &creds); err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"bad request body"}`}, nil
	}
	if !IsValidEmail(creds.Email) {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"Invalid Email Format"}`}, nil
	}
	userID, Password, err := models.GetUserDetail(creds.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"User Not Found"}`}, nil
		}
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	if utils.CheckPasswordHash(creds.Password, Password) == false {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"UnAuthorized"}`}, nil
	}
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	auth_token, err := utils.GenerateToken(creds.Email, int64(userID),secretkey)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	responseBody := map[string]string{
		"path":   req.RawPath,
		"method": req.RequestContext.HTTP.Method,
		"body":   auth_token,
	}
	body_string, err := json.Marshal(responseBody)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: 200, Body: string(body_string)}, nil
}

func HandleSignUp(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var creds SignUpReq
	log.Println("Signup request received")
	if err := json.Unmarshal([]byte(req.Body), &creds); err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"bad request body"}`}, nil
	}

	log.Println("Before decoding JSON")
	strength, _ := utils.ValidatePassword(creds.Password)
	if !strength {
		return events.APIGatewayV2HTTPResponse{StatusCode: 422, Body: `{"error":"password too weak"}`}, nil
	}
	if !IsValidEmail(creds.Email) {
		return events.APIGatewayV2HTTPResponse{StatusCode: 422, Body: `{"error":"invalid email"}`}, nil
	}
	if creds.Name == "" {
		return events.APIGatewayV2HTTPResponse{StatusCode: 422, Body: `{"error":"name is required"}`}, nil
	}
	num := rand.IntN(9000) + 1000
	log.Println("Before CreateUser")
	err := models.CreateUsers(creds.Name, creds.Email, creds.Password, num)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	log.Println("After CreateUser")
	log.Println("Before Sending Email")
	if email.SendMail([]string{creds.Email}, num, "Please Verify Your Email Address") != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	log.Println("After Sending email")
	responseBody := map[string]string{
		"message": "verification email sent",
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

func SignUpEmailVerification(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var creds VerifYEmail
	if err := json.Unmarshal([]byte(req.Body), &creds); err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"bad request body"}`}, nil
	}
	otp, userid, exp, err := models.GetOtp(creds.Email)
	if time.Now().After(exp) {
		if models.DeleteUser(userid) != nil {
			return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
		}
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"User Not Found"}`}, nil
	}
	if err != nil {
		if err == sql.ErrNoRows {
			return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"User Not Found"}`}, nil
		}
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"User Not Found"}`}, nil
	}
	if creds.Otp != otp {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"OTP didn't Matched Try Again"}`}, nil
	}
	if models.SetFlag(creds.Email) != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	authToken, err := utils.GenerateToken(creds.Email, int64(userid),secretkey)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	responseBody := map[string]string{
		"token": authToken,
	}
	body_string, err := json.Marshal(responseBody)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: 200, Body: string(body_string)}, nil
}

func HandleResetPassword(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var Gmail GetEmail
	if err := json.Unmarshal([]byte(req.Body), &Gmail); err != nil {
		log.Printf("bad request body: %s", err.Error())
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"bad request body"}`}, nil
	}
	log.Println(Gmail.Email)
	otp := rand.IntN(9000) + 1000
	if email.SendMail([]string{Gmail.Email}, otp, "Your One Time Password(OTP) for Login") != nil {
		log.Println("SendMail failed")
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}

	if err := models.SetOTPandTime(Gmail.Email, otp); err != nil {
		log.Printf("SetOTPandTime failed: %s", err.Error())
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}

	responseBody := map[string]string{"message": "verification email sent"}
	bodyBytes, err := json.Marshal(responseBody)
	if err != nil {
		log.Printf("marshal failed: %s", err.Error())
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: 201,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(bodyBytes),
	}, nil
}

func HandleEmailverifyForPass(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {

	var ForgotPass ResetPassword
	if err := json.Unmarshal([]byte(req.Body), &ForgotPass); err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 400, Body: `{"error":"bad request body"}`}, nil
	}
	otp, _, exp, err := models.GetOtp(ForgotPass.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"invalid or expired otp"}`}, nil
		}
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}

	if time.Now().After(exp) {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"invalid or expired otp"}`}, nil
	}

	if ForgotPass.Otp != otp {
		return events.APIGatewayV2HTTPResponse{StatusCode: 401, Body: `{"error":"invalid or expired otp"}`}, nil
	}
	strength, _ := utils.ValidatePassword(ForgotPass.Pass)
	if !strength {
		return events.APIGatewayV2HTTPResponse{StatusCode: 422, Body: `{"error":"password too weak"}`}, nil
	}
	userId, err := models.ResetPassword(ForgotPass.Email, ForgotPass.Pass)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	var secretkey string = os.Getenv("SECRETKEY")
	if secretkey == ""{
		return events.APIGatewayV2HTTPResponse{StatusCode: 404, Body: `{"error":"Failed To Fetch The Secret Key"}`}, nil
	}
	authToken, err := utils.GenerateToken(ForgotPass.Email, int64(userId),secretkey)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	responseBody := map[string]string{
		"token": authToken,
	}
	body_string, err := json.Marshal(responseBody)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: `{"error":"something went wrong"}`}, nil
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: 200, Body: string(body_string)}, nil
}
