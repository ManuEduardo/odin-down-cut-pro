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

	// Verificar e instalar FFmpeg si es necesario
	utils.LogInfo("Verificando FFmpeg...")
	if err := downloader.CheckAndInstallFFmpeg(); err != nil {
		utils.LogInfo("⚠️  Advertencia FFmpeg: " + err.Error())
		utils.LogInfo("🔧 La fragmentación de videos no estará disponible")
	} else {
		utils.LogInfo("✅ FFmpeg verificado correctamente")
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
	mux.HandleFunc("/fragment-video", handlers.FragmentVideo) // Nueva ruta para fragmentar videos
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	utils.LogInfo("✅ Todas las dependencias están listas")
	log.Println("🚀 Servidor iniciado en http://localhost:8080")
	log.Println("📁 Videos se guardarán en: ./videos/")
	log.Println("📂 Playlists se guardarán en: ./playlists/")
	log.Println("✂️  Fragmentos se guardarán en: ./fragments/")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// printBanner muestra el banner de inicio
func printBanner() {
	banner := `
╔══════════════════════════════════════════════════════════╗
║                                                          ║
║    🎥 ODIN DOWNLOADER GO                                 ║
║    📺 Descargador de videos y playlists                  ║
║    ✂️  Fragmentador de videos                            ║
║    ⚡ Con barra de progreso en tiempo real               ║
║                                                          ║
╚══════════════════════════════════════════════════════════╝
`
	log.Println(banner)
}

// createDirectories crea los directorios necesarios para las descargas
func createDirectories() {
	dirs := []string{"videos", "playlists", "temp", "bin", "fragments"}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			utils.LogInfo("Advertencia: No se pudo crear directorio " + dir + ": " + err.Error())
		} else {
			utils.LogInfo("📁 Directorio creado/verificado: " + dir)
		}
	}
}
