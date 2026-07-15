package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Service struct {
	client    *s3.Client
	presigner *s3.PresignClient
	bucket    string
}

func NewS3Service(cfg aws.Config) *S3Service {
	client := s3.NewFromConfig(cfg)
	presigner := s3.NewPresignClient(client)
	return &S3Service{
		client:    client,
		presigner: presigner,
		bucket:    os.Getenv("AWS_BUCKET_NAME"),
	}
}

func (s *S3Service) GenerateUploadURL(ctx context.Context, fileName string, contentType string) (string, string, error) {

	key := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), fileName)

	request, err := s.presigner.PresignPutObject(ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
		s3.WithPresignExpires(15*time.Minute),
	)

	if err != nil {
		return "", "", err
	}

	return request.URL, key, nil
}

func (s *S3Service) GenerateDownloadURL(ctx context.Context, key string) (string, error) {

	request, err := s.presigner.PresignGetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		},
		s3.WithPresignExpires(15*time.Minute),
	)

	if err != nil {
		return "", err
	}

	return request.URL, nil
}
