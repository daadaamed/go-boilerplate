package services

import (
	"bytes"
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"io"
	"mime"
	"path/filepath"
	"time"
)

const (
	private = types.ObjectCannedACLPrivate
	public  = types.ObjectCannedACLPublicRead
)

type S3 interface {
	// Upload public: types.ObjectCannedACLPublicRead | private: ObjectCannedACLPrivate
	Upload(ctx context.Context, isPublic bool, location, fileName string, fileData []byte) (string, error)
	GetWithPreSigned(ctx context.Context, location string) (string, error)
	Delete(ctx context.Context, location string) error
}

type S3Impl struct {
	manager *manager.Uploader
	bucket  string
	cl      *s3.Client
}

func NewS3Service(cl *s3.Client, b string) *S3Impl {
	m := manager.NewUploader(cl)
	return &S3Impl{
		manager: m,
		bucket:  b,
		cl:      cl,
	}
}

func (s *S3Impl) Upload(ctx context.Context, isPublic bool, location, fileName string, fileData []byte) (string, error) {
	// Create an io.Reader from the byte slice
	fileReader := bytes.NewReader(fileData)

	acl := private
	if isPublic {
		acl = public
	}

	// Call the internal upload method with the io.Reader
	return s.upload(ctx, acl, fileReader, determineContentType(fileName), location, fileName)
}

func (s *S3Impl) GetWithPreSigned(ctx context.Context, location string) (string, error) {
	return s.getPresignedURL(ctx, location)
}

func (s *S3Impl) Delete(ctx context.Context, location string) error {
	_, err := s.cl.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(location),
	})

	return err
}

func (s *S3Impl) upload(ctx context.Context, acl types.ObjectCannedACL, file io.Reader, contentType, location, name string) (string, error) {
	result, err := s.manager.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(fmt.Sprintf("%s/%s", location, name)),
		ContentType: aws.String(contentType),
		Body:        file,
		ACL:         acl,
	})

	if err != nil {
		return "", err
	}

	return result.Location, nil
}

func (s *S3Impl) getPresignedURL(ctx context.Context, filepath string) (string, error) {
	preSignClient := s3.NewPresignClient(s.cl)
	presignParams := &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(filepath),
	}

	// Apply an expiration via an option function
	presignDuration := func(po *s3.PresignOptions) {
		po.Expires = 15 * time.Minute
	}

	presignResult, err := preSignClient.PresignGetObject(ctx, presignParams, presignDuration)

	if err != nil {
		return "", err
	}

	return presignResult.URL, nil
}

func determineContentType(filePath string) string {
	// Use mime package to determine the content type based on the file extension
	contentType := mime.TypeByExtension(filepath.Ext(filePath))
	if contentType == "" {
		contentType = "application/octet-stream" // Default to binary stream if type can't be determined
	}
	return contentType
}
