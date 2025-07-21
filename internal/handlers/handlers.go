package handlers

import (
	"encoding/json"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"youtube-downloader-go/internal/downloader"
)

type VideoRequest struct {
	URL  string `json:"url"`
	Tipo string `json:"tipo"` // video o audio
}

type PlaylistRequest struct {
	URL  string `json:"url"`
	Modo string `json:"modo"` // video o audio
}

func HomePage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Error al cargar la plantilla", 500)
		return
	}
	tmpl.Execute(w, nil)
}

func DownloadVideo(w http.ResponseWriter, r *http.Request) {
	var req VideoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Formato inválido", http.StatusBadRequest)
		return
	}

	go func() {
		if req.Tipo == "audio" {
			downloader.DownloadAudio(req.URL)
		} else {
			downloader.DownloadVideo(req.URL)
		}
	}()

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Descarga en proceso",
	})
}

func DownloadPlaylist(w http.ResponseWriter, r *http.Request) {
	var req PlaylistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Formato inválido", http.StatusBadRequest)
		return
	}

	go downloader.DownloadPlaylist(req.URL, req.Modo)

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Playlist en proceso",
	})
}

func ProcessFile(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20) // 10MB max

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No se pudo leer el archivo", http.StatusBadRequest)
		return
	}
	defer file.Close()

	modo := r.FormValue("modo")

	tempDir := os.TempDir()
	filePath := filepath.Join(tempDir, handler.Filename)
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "No se pudo guardar temporalmente el archivo", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	go downloader.ProcessFile(filePath, modo)

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Archivo procesado",
	})
}
