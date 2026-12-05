package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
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
