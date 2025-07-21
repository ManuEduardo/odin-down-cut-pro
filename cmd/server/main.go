package main

import (
	"log"
	"net/http"
	"youtube-downloader-go/internal/handlers"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomePage)
	mux.HandleFunc("/download-video", handlers.DownloadVideo)
	mux.HandleFunc("/download-playlist", handlers.DownloadPlaylist)
	mux.HandleFunc("/process-file", handlers.ProcessFile)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("🚀 Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
