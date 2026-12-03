package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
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

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	// TODO: implement the upload here
	const maxMemory = 10 << 2
	err = r.ParseMultipartForm(maxMemory)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error parsing form data", err)
		return
	}
	file, header, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting data and headers", err)
		return
	}
	mediaType, _, err := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error parsing media type", err)
		return
	}
	if mediaType != "image/jpeg" && mediaType != "image/png" {
		respondWithError(w, http.StatusInternalServerError, "unsupported media type. Only jpg and png images allowed", errors.New("unsupported media"))
		return
	}
	imageData, err := io.ReadAll(file)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error reading image data", err)
	}
	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error getting video metadata", err)
		return
	}
	if video.UserID != userID {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	// contentType := header.Header.Get("Content-Type")
	var imageThumbnail thumbnail
	imageThumbnail.data = imageData
	imageThumbnail.mediaType = mediaType

	// encodedData := base64.StdEncoding.EncodeToString(imageData)
	// dataURL := fmt.Sprintf("data:%s;base64,%s", mediaType, encodedData)
	// video.ThumbnailURL = &dataURL
	extension := mediaType[6:]
	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error reand.Read", err)
		return
	}
	videoName := base64.RawURLEncoding.EncodeToString(b)
	path := filepath.Join(cfg.assetsRoot, (videoName + "." + extension))
	osFile, err := os.Create(path)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating thumbnail file on file system", err)
		return
	}
	reader := bytes.NewReader(imageData)
	_, err = io.Copy(osFile, reader)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error copying contents", err)
		return
	}
	url := fmt.Sprintf("http://localhost:8091/assets/%s.%s", videoName, extension)
	video.ThumbnailURL = &url
	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error updating video", err)
	}

	respondWithJSON(w, http.StatusOK, video)
}
