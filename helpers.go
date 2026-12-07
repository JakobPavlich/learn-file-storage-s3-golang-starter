package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/database"
)

func getVideoAspectRatio(filePath string) (string, error) {
	cmd := exec.Command("ffprobe", "-v", "error", "-print_format", "json", "-show_streams", filePath)
	var b bytes.Buffer
	var b2 bytes.Buffer
	cmd.Stdout = &b
	cmd.Stderr = &b2
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("ffprobe failed: %v, stderr: %s", err, b2.String())
	}
	type streams struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	type aspect struct {
		Streams []streams `json:"streams"`
	}
	var aspectRatio aspect
	err = json.Unmarshal(b.Bytes(), &aspectRatio)
	if err != nil {
		return "", err
	}
	width := aspectRatio.Streams[0].Width
	height := aspectRatio.Streams[0].Height
	ratio := float64(width) / float64(height)
	var ratioCategory string
	if ratio > 1.7 && ratio < 1.85 {
		ratioCategory = "16:9"
	} else if ratio > 0.5 && ratio < 0.6 {
		ratioCategory = "9:16"
	} else {
		ratioCategory = "other"
	}
	return ratioCategory, nil
}

func processVideoForFastStart(filePath string) (string, error) {
	outputFilePath := filePath + ".processing"
	cmd := exec.Command("ffmpeg", "-i", filePath, "-c", "copy", "-movflags", "faststart", "-f", "mp4", outputFilePath)
	err := cmd.Run()
	if err != nil {
		return "", err
	}
	return outputFilePath, nil
}

func generatePresignedURL(s3Client *s3.Client, bucket, key string, expireTime time.Duration) (string, error) {
	client := s3.NewPresignClient(s3Client)
	var params s3.GetObjectInput
	params.Bucket = &bucket
	params.Key = &key

	request, err := client.PresignGetObject(context.Background(), &params, s3.WithPresignExpires(expireTime))
	if err != nil {
		return "", err
	}
	return request.URL, nil
}

func (cfg *apiConfig) dbVideoToSignedVideo(video database.Video) (database.Video, error) {
	var bucket, key string
	if video.VideoURL == nil {
		return video, nil
	} else {
		url := *video.VideoURL
		urlSplit := strings.Split(url, ",")
		if len(urlSplit) < 2 {
			return video, nil
		}
		bucket, key = urlSplit[0], urlSplit[1]
	}
	presignedURL, err := generatePresignedURL(cfg.s3Client, bucket, key, 5*time.Minute)
	if err != nil {
		return database.Video{}, err
	}
	video.VideoURL = &presignedURL
	return video, nil
}
