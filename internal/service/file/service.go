package file

import (
	"ilmafood/internal/config"
	"mime/multipart"

	"github.com/minio/minio-go/v7"
)

type IService interface {
	UploadImage(image *multipart.FileHeader) string
}

type service struct {
	client *minio.Client
	cfg    *config.Config
}

func NewService(client *minio.Client, cfg *config.Config) IService {
	return &service{
		client: client,
		cfg:    cfg,
	}
}
