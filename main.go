package main

import (
	"context"
	"fmt"
	"net/http"

	"instagram-backend/storage"

	"github.com/minio/minio-go/v7"
)

const bucket = "photos"

func main() {
	// подключаем MinIO
	storage.InitMinio()

	// создаём bucket (если нет)
	err := storage.Client.MakeBucket(context.Background(), bucket, minio.MakeBucketOptions{})
	if err != nil {
		exists, _ := storage.Client.BucketExists(context.Background(), bucket)
		if !exists {
			panic(err)
		}
	}

	http.HandleFunc("/upload", uploadHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", 405)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "File error", 400)
		return
	}
	defer file.Close()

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

	url := fmt.Sprintf("http://localhost:9000/%s/%s", bucket, header.Filename)

	w.Write([]byte(url))
}
