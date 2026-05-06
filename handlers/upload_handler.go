package handlers

import (
	"context"
	"fmt"
	"net/http"

	"instagram-backend/storage"

	"github.com/minio/minio-go/v7"
)

const bucket = "photos"

func UploadHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", 405)
		return
	}

	// 1. берем файл
	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "File error", 400)
		return
	}
	defer file.Close()

	// 2. отправляем в MinIO
	_, err = storage.Client.PutObject(
		context.Background(),
		bucket,
		header.Filename,
		file,
		-1,
		minio.PutObjectOptions{
			ContentType: "image/jpeg",
		},
	)

	if err != nil {
		http.Error(w, "Upload error", 500)
		return
	}

	// 3. возвращаем ссылку
	url := fmt.Sprintf("http://localhost:9000/%s/%s", bucket, header.Filename)

	w.Write([]byte(url))
}
