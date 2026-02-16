package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3Client *s3.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("us-west-2"))
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}
	s3Client = s3.NewFromConfig(cfg)
}

// GET /split?bucket=BUCKET&key=KEY&chunks=3
// Reads the file from S3, splits into N chunks, uploads them back, returns chunk keys.
func splitHandler(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")
	chunksStr := r.URL.Query().Get("chunks")
	if bucket == "" || key == "" {
		http.Error(w, "missing bucket or key", http.StatusBadRequest)
		return
	}
	numChunks := 3
	if chunksStr != "" {
		fmt.Sscanf(chunksStr, "%d", &numChunks)
	}

	// Read file from S3
	out, err := s3Client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get S3 object: %v", err), http.StatusInternalServerError)
		return
	}
	defer out.Body.Close()
	data, err := io.ReadAll(out.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read body: %v", err), http.StatusInternalServerError)
		return
	}

	text := string(data)
	words := strings.Fields(text)
	chunkSize := len(words) / numChunks

	var chunkKeys []string
	for i := 0; i < numChunks; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == numChunks-1 {
			end = len(words) // last chunk gets the remainder
		}
		chunk := strings.Join(words[start:end], " ")

		chunkKey := fmt.Sprintf("chunks/chunk_%d.txt", i)
		_, err := s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(chunkKey),
			Body:   strings.NewReader(chunk),
		})
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to upload chunk %d: %v", i, err), http.StatusInternalServerError)
			return
		}
		chunkKeys = append(chunkKeys, chunkKey)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"bucket":     bucket,
		"chunk_keys": chunkKeys,
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/split", splitHandler)
	log.Printf("Splitter listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
