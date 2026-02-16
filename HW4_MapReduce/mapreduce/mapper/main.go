package main

//Imports standard libraries for HTTP server, logging, JSON, string processing, etc.
//Imports AWS SDK v2 packages for loading AWS config and calling S3.
import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"unicode"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Declares a global S3 client pointer
var s3Client *s3.Client

// set up AWS SDK + S3 client
func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("us-west-2"))
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}
	s3Client = s3.NewFromConfig(cfg)
}

// cleanWord removes punctuation and lowercases
func cleanWord(w string) string {
	return strings.TrimFunc(strings.ToLower(w), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// GET /map?bucket=BUCKET&key=chunks/chunk_0.txt
// Reads a chunk from S3, counts words, saves result JSON to S3.
func mapHandler(w http.ResponseWriter, r *http.Request) {
	//Defines the HTTP handler for /map.
	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")

	//Reads query parameters bucket and key from the URL.
	if bucket == "" || key == "" {
		http.Error(w, "missing bucket or key", http.StatusBadRequest)
		return
	}

	// Read chunk from S3
	// Calls S3 GetObject to fetch the file at s3://bucket/key.
	out, err := s3Client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get S3 object: %v", err), http.StatusInternalServerError)
		return
	}

	//Ensures the S3 response body stream is closed when the function finishes.
	defer out.Body.Close()
	data, err := io.ReadAll(out.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read body: %v", err), http.StatusInternalServerError)
		return
	}

	// Count words
	//Creates a map from word -> count.
	counts := make(map[string]int)
	words := strings.Fields(string(data))
	for _, w := range words {
		cleaned := cleanWord(w)
		if cleaned != "" {
			counts[cleaned]++
		}
	}

	// Save result to S3
	//Converts the counts map into JSON bytes.
	resultJSON, _ := json.Marshal(counts)

	//Builds the output key name
	resultKey := strings.Replace(key, "chunks/", "results/", 1)
	resultKey = strings.Replace(resultKey, ".txt", ".json", 1)

	//Uploads the JSON result to S3
	_, err = s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(resultKey),
		Body:   strings.NewReader(string(resultJSON)),
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to upload result: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"bucket":     bucket,
		"result_key": resultKey,
		"word_count": len(counts),
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/map", mapHandler)
	log.Printf("Mapper listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
