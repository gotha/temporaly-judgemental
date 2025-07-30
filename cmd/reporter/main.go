package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	s3Endpoint = "http://localhost:9000"
	s3Bucket   = "mybucket2"
)

func init() {
	if v := os.Getenv("S3_ENDPOINT"); v != "" {
		s3Endpoint = v
	}
	if v := os.Getenv("S3_BUCKET"); v != "" {
		s3Bucket = v
	}
}

func createS3Client() (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			"admin123", "admin123", "",
		)),
		config.WithRegion("us-east-1"),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(s3Endpoint)
		o.UsePathStyle = true
	})

	return client, nil
}

func downloadAndReadAllFiles(s3client *s3.Client, bucketName string, cb func(string, string) error) error {
	listInput := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucketName),
	}

	ctx := context.Background()
	paginator := s3.NewListObjectsV2Paginator(s3client, listInput)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("failed to list objects: %v", err)
		}

		for _, object := range page.Contents {
			objectKey := aws.ToString(object.Key)

			getInput := &s3.GetObjectInput{
				Bucket: aws.String(bucketName),
				Key:    aws.String(objectKey),
			}

			result, err := s3client.GetObject(ctx, getInput)
			if err != nil {
				log.Printf("Error getting object %s: %v", objectKey, err)
				continue
			}

			content, err := io.ReadAll(result.Body)
			result.Body.Close()
			if err != nil {
				return fmt.Errorf("failed to read object %s: %v", objectKey, err)
			}

			if err := cb(objectKey, string(content)); err != nil {
				return fmt.Errorf("callback error for %s: %v", objectKey, err)
			}
		}
	}

	return nil
}

func main() {
	s3Client, err := createS3Client()
	if err != nil {
		log.Fatalf("Failed to create S3 client: %v", err)
	}

	numItems := 0
	okItems := 0
	err = downloadAndReadAllFiles(s3Client, s3Bucket, func(fileName, content string) error {
		numItems++
		data := struct {
			Value string `json:"value"`
		}{}
		if err := json.Unmarshal([]byte(content), &data); err != nil {
			return err
		}

		verdict := struct {
			Verdict bool `json:"verdict"`
		}{}
		if err := json.Unmarshal([]byte(data.Value), &verdict); err != nil {
			return err
		}

		if verdict.Verdict {
			okItems++
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Total items: %d, OK items: %d\n", numItems, okItems)
}
