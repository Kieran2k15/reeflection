package dive

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type S3Store struct {
	client *s3.Client
	bucket string
}

func NewS3Store(client *s3.Client, bucket string) *S3Store {
	return &S3Store{client: client, bucket: bucket}
}

// Get a dive file from S3
func (s *S3Store) GetFile(ctx context.Context, key string) ([]byte, error) {

	object, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		return nil, err
	}

	defer object.Body.Close()

	return io.ReadAll(object.Body)
}

// Deletes a file. Deleting a file that isn't there is not an error
func (s *S3Store) DeleteFile(ctx context.Context, key string) error {

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	return err
}

// Whether a file is there. Without s3:ListBucket, S3 answers a missing file with 403 rather than 404, so both mean no
func (s *S3Store) FileExists(ctx context.Context, key string) (bool, error) {

	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	var responseErr *awshttp.ResponseError
	if errors.As(err, &responseErr) && (responseErr.HTTPStatusCode() == http.StatusNotFound || responseErr.HTTPStatusCode() == http.StatusForbidden) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func (s *S3Store) SaveFile(ctx context.Context, key string, body []byte, contentType string) error {

	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(body),
		ContentType: aws.String(contentType),

		// Conditional write: only save if nothing exists at this key yet.
		// S3 checks and writes in one step, so two uploads at once can't both write.
		IfNoneMatch: aws.String("*"),
	})

	// S3 refuses the write with "PreconditionFailed" when the file is already there
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == "PreconditionFailed" {
		return ErrFileExists
	}

	return err
}
