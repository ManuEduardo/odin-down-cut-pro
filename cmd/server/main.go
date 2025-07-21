package main

import (
	"log"
	"net/http"
	"os"
	"youtube-downloader-go/internal/downloader"
	"youtube-downloader-go/internal/handlers"
	"youtube-downloader-go/internal/utils"
)

func main() {
	// Banner de inicio
	printBanner()

	// Verificar e instalar yt-dlp si es necesario
	utils.LogInfo("Verificando dependencias...")
	if err := downloader.CheckAndInstallYtDlp(); err != nil {
		log.Fatalf("❌ Error configurando yt-dlp: %v", err)
	}

	// Crear directorios necesarios
	createDirectories()

	// Iniciar visualización de progreso
	downloader.StartProgressDisplay()
	defer downloader.StopProgressDisplay()

	// Configurar rutas
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomePage)
	mux.HandleFunc("/download-video", handlers.DownloadVideo)
	mux.HandleFunc("/download-playlist", handlers.DownloadPlaylist)
	mux.HandleFunc("/process-file", handlers.ProcessFile)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	utils.LogInfo("✅ Todas las dependencias están listas")
	log.Println("🚀 Servidor iniciado en http://localhost:8080")
	log.Println("📁 Videos se guardarán en: ./videos/")
	log.Println("📂 Playlists se guardarán en: ./playlists/")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// printBanner muestra el banner de inicio
func printBanner() {
	banner := `
╔══════════════════════════════════════════════════════════╗
║                                                          ║
║    🎥 YOUTUBE DOWNLOADER GO                              ║
║    📺 Descargador de videos y playlists                 ║
║    ⚡ Con barra de progreso en tiempo real               ║
║                                                          ║
╚══════════════════════════════════════════════════════════╝
`
	log.Println(banner)
}

// createDirectories crea los directorios necesarios para las descargas
func createDirectories() {
	dirs := []string{"videos", "playlists", "temp", "bin"}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			utils.LogInfo("Advertencia: No se pudo crear directorio " + dir + ": " + err.Error())
		} else {
			utils.LogInfo("📁 Directorio creado/verificado: " + dir)
		}
	}
}
