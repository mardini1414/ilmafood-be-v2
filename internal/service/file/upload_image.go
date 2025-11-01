package file

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

func (s *service) UploadImage(image *multipart.FileHeader) string {
	ctx := context.Background()
	buffer, _ := image.Open()
	name := "/assets/product/image" + uuid.NewString() + filepath.Ext(image.Filename)
	contenType := image.Header.Get("content-type")

	_, err := s.client.PutObject(ctx, s.cfg.MinioBucket, name, buffer, image.Size, minio.PutObjectOptions{
		ContentType: contenType,
	})

	if err != nil {
		log.Fatal(err)
	}

	imageUrl := fmt.Sprintf("%s/%s%s", s.cfg.MinioEndpoint, s.cfg.MinioBucket, name)

	return imageUrl
}
