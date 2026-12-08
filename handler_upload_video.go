package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadVideo(w http.ResponseWriter, r *http.Request) {
	const maxMemory = 1 << 30
	r.Body = http.MaxBytesReader(w, r.Body, maxMemory)
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}
	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting video metadata", err)
		return
	}
	// video, err = cfg.dbVideoToSignedVideo(video)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	if video.UserID != userID {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	file, header, err := r.FormFile("video")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting data and headers", err)
		return
	}
	defer file.Close()
	mediaType, _, err := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error parsing media type", err)
		return
	}
	if mediaType != "video/mp4" {
		respondWithError(w, http.StatusInternalServerError, "unsupported media type. Only video/mp4 allowed", errors.New("unsupported media"))
		return
	}
	tempFile, err := os.CreateTemp("", "tubely-upload.mp4")
	if err != nil {
		log.Fatal(err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()
	_, err = io.Copy(tempFile, file)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error copying contents", err)
		return
	}
	_, err = tempFile.Seek(0, io.SeekStart)
	if err != nil {
		log.Fatal(err)
	}
	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error reand.Read", err)
		return
	}
	aspectRatio, err := getVideoAspectRatio(tempFile.Name())
	fmt.Println(aspectRatio)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting aspect ratio", err)
		return
	}
	prefix := "other"
	if aspectRatio == "16:9" {
		prefix = "landscape"
	}
	if aspectRatio == "9:16" {
		prefix = "portrait"
	}
	videoName := prefix + "/" + base64.RawURLEncoding.EncodeToString(b) + ".mp4"
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error setting fast start", err)
		return
	}
	videoPath, err := processVideoForFastStart(tempFile.Name())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error setting fast start", err)
	}
	processedFile, err := os.Open(videoPath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error opening processed file from outpfilepath", err)
		return
	}
	defer os.Remove(processedFile.Name())
	defer processedFile.Close()
	var params s3.PutObjectInput
	params.Bucket = &cfg.s3Bucket
	params.Key = &videoName
	params.Body = processedFile
	params.ContentType = &mediaType
	_, err = cfg.s3Client.PutObject(context.Background(), &params)
	if err != nil {
		log.Fatal(err)
	}
	// url := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", cfg.s3Bucket, cfg.s3Region, videoName)
	url := fmt.Sprintf("%s/%s", cfg.s3CfDistribution, videoName)
	video.VideoURL = &url
	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error updating video", err)
	}
}
