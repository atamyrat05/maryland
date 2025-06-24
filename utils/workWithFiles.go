package utils

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

func CreateFile(file *multipart.FileHeader) (string, error) {
	if _, err := os.Stat("uploads"); os.IsNotExist(err) {
		os.Mkdir("uploads", os.ModePerm)
	}

	src, err := file.Open()
	if err != nil {
		return "", errors.New("error opening file")
	}
	defer src.Close()

	buffer := make([]byte, 512)
	if _, err := src.Read(buffer); err != nil {
		return "", errors.New("error reading file")
	}

	filename := file.Filename
	isSvgFile := strings.HasSuffix(strings.ToLower(filename), ".svg")

	contentType := http.DetectContentType(buffer)
	allowedTypes := map[string]bool{
		"image/jpeg":    true,
		"image/png":     true,
		"image/webp":    true,
		"image/svg+xml": true,
		"image/svg":     true,
	}

	if !allowedTypes[contentType] && !isSvgFile {
		return "", errors.New("only image files (jpg, png, webp, svg) are allowed")
	}

	var ext string
	if contentType == "image/svg+xml" || isSvgFile {
		ext = ".svg"
	} else {
		ext = ".webp"
	}

	newFilename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filePath := filepath.Join("uploads", newFilename)

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", errors.New("error rewinding file")
	}

	outFile, err := os.Create(filePath)
	if err != nil {
		return "", errors.New("error creating file")
	}
	defer outFile.Close()

	if _, err = io.Copy(outFile, src); err != nil {
		return "", errors.New("error writing file")
	}

	return "/uploads/" + newFilename, nil
}

func RemoveFile(path string) error {
	currentDir, err := os.Getwd()
	if err != nil {
		return err
	}

	filePath := filepath.Join(currentDir, path)
	if err = os.Remove(filePath); err != nil {
		return err
	}
	return nil
}
func RemoveVideo(path string) error {
	currentDir, err := os.Getwd()
	if err != nil {
		return err
	}

	filePath := filepath.Join(currentDir, filepath.Dir(path))
	if err = os.RemoveAll(filePath); err != nil {
		return err
	}
	return nil
}

func ConvertVideoFilesToHLS(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", errors.New("failed to open uploaded file")
	}
	defer src.Close()

	uid := uuid.New().String()
	dirPath := filepath.Join("uploads/videos", uid)
	if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
		return "", errors.New("failed to create dir")
	}

	outputPath := filepath.Join(dirPath, "index.m3u8")

	ffmpegPath := `C:\Users\atamy\AppData\Local\ffmpeg-7.1.1-essentials_build\bin\ffmpeg.exe`

	cmd := exec.Command(
		ffmpegPath,
		"-i", "pipe:0",
		"-codec:", "copy",
		"-start_number", "0",
		"-hls_time", "10",
		"-hls_list_size", "0",
		"-f", "hls",
		outputPath,
	)

	ffmpegStdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	go func() {
		defer ffmpegStdin.Close()
		io.Copy(ffmpegStdin, src)
	}()

	if err := cmd.Wait(); err != nil {
		return "", fmt.Errorf("ffmpeg failed: %s\n%s", err, stderr.String())
	}

	return "/uploads/videos/" + uid + "/index.m3u8", nil
}
