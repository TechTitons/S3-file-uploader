# Go AWS S3 Pre-Signed URL Service

A REST API written in **Golang** that generates **Amazon S3 Pre-Signed Upload URLs** and **Pre-Signed Download URLs** using the AWS SDK v2.

The application never uploads or downloads files itself. Instead, it generates temporary URLs that allow clients (such as Postman, web applications, or mobile apps) to interact directly with Amazon S3.

---

# Features

- Generate Pre-Signed Upload URLs
- Generate Pre-Signed Download URLs
- AWS SDK for Go v2
- Clean Project Structure
- Docker Support
- Docker Compose Support
- REST API
- JSON Responses

---

# Tech Stack

- Golang
- AWS SDK v2
- Amazon S3
- Chi Router
- Docker

---

# Project Structure

```
go-aws-s3-uploader/

cmd/
    server/

internal/
    config/
    handler/
    model/
    routes/
    service/

Dockerfile
docker-compose.yml
README.md
```

---

# Environment Variables

Create a `.env` file.

```env
AWS_REGION=ap-south-1

AWS_ACCESS_KEY_ID=YOUR_ACCESS_KEY

AWS_SECRET_ACCESS_KEY=YOUR_SECRET_KEY

AWS_BUCKET_NAME=YOUR_BUCKET_NAME
```

---

# Install Dependencies

```bash
go mod tidy
```

---

# Run Locally

```bash
go run ./cmd/server
```

Server starts on

```
http://localhost:8080
```

---

# Docker

Build

```bash
docker compose build
```

Run

```bash
docker compose up
```

Stop

```bash
docker compose down
```

---

# API

## Generate Upload URL

### Request

POST

```
/presigned-upload-url
```

Body

```json
{
    "file_name":"resume.pdf",
    "content_type":"application/pdf"
}
```

Response

```json
{
    "key":"uploads/172000000_resume.pdf",
    "upload_url":"https://..."
}
```

---

## Upload File

Method

```
PUT
```

URL

```
upload_url
```

Headers

```
Content-Type: application/pdf
```

Body

```
Binary
```

Choose your file.

Expected Response

```
200 OK
```

---

## Generate Download URL

GET

```
/presigned-download-url?key=uploads/172000000_resume.pdf
```

Response

```json
{
    "download_url":"https://..."
}
```

---

## Download File

Method

```
GET
```

Use the returned download URL.

The file will be downloaded directly from Amazon S3.

---

# API Flow

```
POST /presigned-upload-url
        │
        ▼
Generate Upload URL
        │
        ▼
Client uploads file directly to S3
        │
        ▼
Generate Download URL
        │
        ▼
Client downloads file directly from S3
```

---

# Future Improvements

- Delete Object API
- List Objects API
- Generate Folder Support
- JWT Authentication
- File Type Validation
- File Size Validation
- Structured Logging
- Unit Tests
- GitHub Actions CI/CD

---

# Author

TechTitons