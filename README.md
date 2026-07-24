# 🚀 SnapURL V1

A **serverless URL shortener** built with **Go**, **AWS Lambda**, **API Gateway**, **PostgreSQL**, and **Redis**.

SnapURL allows users to register with email verification, securely authenticate using JWTs, shorten URLs, manage their links, and redirect visitors efficiently using Redis caching.

---

# ✨ Features

- 🔐 JWT Authentication
- 📧 Email OTP Verification
- 🔑 Forgot Password & Reset Password
- 🔗 URL Shortening
- 🚀 Fast URL Redirects
- 📄 View All User URLs
- 🗑 Delete Individual URLs
- 👤 Delete Account
- ⚡ Redis Cache
- 🗄 PostgreSQL Persistence
- ☁️ AWS Lambda (Serverless)
- 🌐 API Gateway

---

# 🛠 Tech Stack

## Backend

- Go
- AWS Lambda
- API Gateway (HTTP API)
- PostgreSQL
- Redis
- JWT
- bcrypt
- SMTP (Email OTP)

---

## Cloud

- AWS Lambda
- API Gateway
- CloudWatch
- IAM

---

## Database

- PostgreSQL

Stores

- Users
- URLs
- OTPs
- Expiry timestamps

---

## Cache

Redis is used for

- Short URL → Original URL lookup
- Faster redirects
- Cache invalidation on URL deletion
- Cache invalidation on account deletion

---

# 📁 Project Structure

```
SnapURL/

├── handlers/
├── models/
├── utils/
├── database/
├── middleware/
├── bootstrap
├── main.go
└── go.mod
```

---

# 🔐 Authentication Flow

```
Register
    │
    ▼
Receive OTP
    │
    ▼
Verify OTP
    │
    ▼
Receive JWT
    │
    ▼
Access Protected Endpoints
```

---

# 🔗 API Endpoints

---

## Register

### POST

```
/signup
```

### Request

```json
{
  "email": "user@example.com",
  "password": "Password@123"
}
```

---

## Verify Email

### POST

```
/email-verification
```

### Request

```json
{
  "email": "user@example.com",
  "otp": 1234
}
```

### Response

```json
{
  "token": "<JWT>"
}
```

---

## Login

### POST

```
/login
```

### Request

```json
{
  "email": "user@example.com",
  "password": "Password@123"
}
```

### Response

```json
{
  "token": "<JWT>"
}
```

---

## Forgot Password

### POST

```
/reset-password
```

### Request

```json
{
  "email": "user@example.com"
}
```

---

## Verify Reset Password

### POST

```
/reset-password/verify
```

### Request

```json
{
  "email": "user@example.com",
  "otp": 1234,
  "pass": "NewPassword@123"
}
```

---

## Create Short URL

### POST

```
/links
```

### Authorization

```
Bearer Token Required
```

### Request

```json
{
  "url": "https://example.com"
}
```

---

## Get All URLs

### GET

```
/links
```

Returns every URL created by the authenticated user.

Authorization required.

---

## Redirect

### GET

```
/{shortcode}
```

Example

```
/AbC12
```

Returns

```
302 Redirect
```

---

## Delete URL

### DELETE

```
/links/{shortcode}
```

Deletes a URL belonging to the authenticated user.

Authorization required.

---

## Delete Account

### DELETE

```
/account
```

Deletes

- User account
- User URLs
- Redis cache entries

Authorization required.

---

# 🧠 Redirect Flow

```
Incoming Request
        │
        ▼
API Gateway
        │
        ▼
Lambda
        │
        ▼
Redis Lookup
        │
   Cache Hit?
    │       │
   Yes      No
    │       │
    ▼       ▼
 Redirect  PostgreSQL
             │
             ▼
       Store in Redis
             │
             ▼
         Redirect User
```

---

# 🔒 Security

- Passwords hashed using bcrypt
- JWT Authentication
- Email OTP Verification
- Protected endpoints
- Input validation
- Authorization checks before every protected operation

---

# 🚀 Deployment

The backend is deployed using

- AWS Lambda
- API Gateway
- IAM Role
- CloudWatch Logs

Deployment artifact

```
bootstrap
```

Build command

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bootstrap .
zip function.zip bootstrap
```

Deploy

```bash
aws lambda update-function-code \
--function-name snapurl-api \
--zip-file fileb://function.zip
```

---

# 📦 Environment Variables

```
DATABASE_URL
REDIS_URL
SECRETKEY
EMAIL
EMAIL_PASSWORD
```

---

# 🔄 Future Improvements

- Custom aliases
- Click analytics
- QR Code generation
- URL expiration
- Rate limiting
- Terraform Infrastructure
- GitHub Actions CI/CD
- Docker deployment
- Kubernetes deployment
- AWS Secrets Manager
- Unit Tests
- Integration Tests

---

# 📈 Architecture

```
                    Browser
                       │
                       ▼
                API Gateway
                       │
                       ▼
                 AWS Lambda
                /          \
               /            \
              ▼              ▼
          PostgreSQL      Redis
               │
               ▼
         Persistent Data
```

---

# 🎯 Learning Objectives

This project was built to gain hands-on experience with:

- Building REST APIs in Go
- Serverless architecture
- AWS Lambda
- API Gateway
- JWT Authentication
- Redis caching
- PostgreSQL integration
- Cloud deployments
- CloudWatch debugging
- IAM permissions
- Environment variable management
- Production API design

---

# 📄 License

This project is intended for learning purposes and personal portfolio use.
