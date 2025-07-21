package downloader

import (
	"os"
	"os/exec"
	"path/filepath"
	"youtube-downloader-go/internal/utils"
)

func DownloadAudio(url string) {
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
		"-x",
		"--audio-format", "mp3",
		"--output", outputTemplate,
		"--progress",
		url)

	utils.LogInfo("Iniciando descarga de audio: " + url)

	// Ejecutar con seguimiento de progreso
	if err := executeWithProgress(cmd, tracker); err != nil {
		utils.LogInfo("Error al descargar audio: " + err.Error())
		tracker.SetError(err.Error())
	} else {
		utils.LogInfo("Audio descargado exitosamente")
		tracker.SetCompleted()
	}
}
