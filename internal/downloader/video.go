package downloader

import (
	"os"
	"os/exec"
	"path/filepath"
	"youtube-downloader-go/internal/utils"
)

func DownloadVideo(url string) {
	// Crear tracker de progreso
	tracker := NewProgressTracker(url)
	defer tracker.Remove()

	// Crear directorio de videos si no existe
	videosDir := "videos"
	if err := os.MkdirAll(videosDir, 0755); err != nil {
		utils.LogInfo("Error creando directorio videos: " + err.Error())
		tracker.SetError("Error creando directorio")
		return
	}

	// Configurar comando
	ytdlpCmd := getYtDlpCommand()
	outputTemplate := filepath.Join(videosDir, "%(title)s.%(ext)s")

	cmd := exec.Command(ytdlpCmd,
		"-f", "best",
		"--output", outputTemplate,
		"--progress",
		url)

	utils.LogInfo("Iniciando descarga de video: " + url)

	// Ejecutar con seguimiento de progreso
	if err := executeWithProgress(cmd, tracker); err != nil {
		utils.LogInfo("Error al descargar video: " + err.Error())
		tracker.SetError(err.Error())
	} else {
		utils.LogInfo("Video descargado exitosamente")
		tracker.SetCompleted()
	}
}
