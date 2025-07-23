package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"youtube-downloader-go/internal/downloader"
	"youtube-downloader-go/internal/utils"
)

// FragmentRequest estructura para la petición de fragmentación
type FragmentRequest struct {
	MaxDuration int `json:"maxDuration"` // Duración máxima en minutos
}

// FragmentResponse estructura para la respuesta
type FragmentResponse struct {
	Status    string   `json:"status"`
	Message   string   `json:"message"`
	Fragments []string `json:"fragments,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// FragmentVideo maneja el endpoint para fragmentar videos
func FragmentVideo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Parsear el form multipart
	err := r.ParseMultipartForm(100 << 20) // 100MB max
	if err != nil {
		respondWithError(w, "Error al parsear el formulario", http.StatusBadRequest)
		return
	}

	// Obtener el archivo de video
	file, handler, err := r.FormFile("video")
	if err != nil {
		respondWithError(w, "No se pudo leer el archivo de video", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Obtener la duración máxima del fragmento
	maxDurationStr := r.FormValue("maxDuration")
	maxDuration, err := strconv.Atoi(maxDurationStr)
	if err != nil || maxDuration <= 0 {
		respondWithError(w, "Duración máxima inválida", http.StatusBadRequest)
		return
	}

	// Validar que el archivo sea un video
	if !isVideoFile(handler.Filename) {
		respondWithError(w, "El archivo no es un video válido", http.StatusBadRequest)
		return
	}

	// Guardar el archivo temporalmente
	tempDir := "temp"
	inputPath := filepath.Join(tempDir, handler.Filename)

	dst, err := os.Create(inputPath)
	if err != nil {
		respondWithError(w, "No se pudo guardar el archivo temporalmente", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		respondWithError(w, "Error al copiar el archivo", http.StatusInternalServerError)
		return
	}

	// Procesar la fragmentación en una goroutine
	go func() {
		defer os.Remove(inputPath) // Limpiar archivo temporal

		fragments, err := processVideoFragmentation(inputPath, maxDuration)
		if err != nil {
			utils.LogInfo(fmt.Sprintf("❌ Error al fragmentar video: %v", err))
			return
		}

		utils.LogInfo(fmt.Sprintf("✅ Video fragmentado exitosamente: %d fragmentos creados", len(fragments)))
	}()

	// Respuesta inmediata
	response := FragmentResponse{
		Status:  "success",
		Message: "Fragmentación iniciada. Los archivos se guardarán en la carpeta 'fragments'",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// processVideoFragmentation procesa la fragmentación del video
func processVideoFragmentation(inputPath string, maxDurationMinutes int) ([]string, error) {
	// Verificar que FFmpeg esté disponible
	if err := checkFFmpeg(); err != nil {
		return nil, fmt.Errorf("FFmpeg no está disponible: %v", err)
	}

	// Obtener la duración total del video
	totalDuration, err := getVideoDuration(inputPath)
	if err != nil {
		return nil, fmt.Errorf("error al obtener duración del video: %v", err)
	}

	utils.LogInfo(fmt.Sprintf("📹 Duración total del video: %.2f minutos", totalDuration))

	// Calcular número de fragmentos
	maxDurationSeconds := float64(maxDurationMinutes * 60)
	totalSegments := int(totalDuration/maxDurationSeconds) + 1

	utils.LogInfo(fmt.Sprintf("🔄 Creando %d fragmentos de máximo %d minutos cada uno", totalSegments, maxDurationMinutes))

	// Crear directorio de fragmentos
	fragmentsDir := "fragments"
	if err := os.MkdirAll(fragmentsDir, 0755); err != nil {
		return nil, fmt.Errorf("error al crear directorio de fragmentos: %v", err)
	}

	var fragments []string
	baseFileName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))

	// Fragmentar el video
	for i := 0; i < totalSegments; i++ {
		startTime := float64(i) * maxDurationSeconds

		// Para el último fragmento, ajustar la duración
		var duration float64
		if i == totalSegments-1 {
			duration = totalDuration - startTime
		} else {
			duration = maxDurationSeconds
		}

		if duration <= 0 {
			break
		}

		outputFileName := fmt.Sprintf("%s_fragment_%02d.mp4", baseFileName, i+1)
		outputPath := filepath.Join(fragmentsDir, outputFileName)

		utils.LogInfo(fmt.Sprintf("⚡ Procesando fragmento %d/%d (%.1f min)", i+1, totalSegments, duration/60))

		err := createVideoFragment(inputPath, outputPath, startTime, duration)
		if err != nil {
			utils.LogInfo(fmt.Sprintf("❌ Error al crear fragmento %d: %v", i+1, err))
			continue
		}

		fragments = append(fragments, outputPath)
		utils.LogInfo(fmt.Sprintf("✅ Fragmento %d creado: %s", i+1, outputFileName))
	}

	return fragments, nil
}

// createVideoFragment crea un fragmento de video usando FFmpeg
func createVideoFragment(inputPath, outputPath string, startSeconds, durationSeconds float64) error {
	ffmpegCmd := downloader.GetFFmpegCommand() // Usar función del downloader

	cmd := exec.Command(ffmpegCmd,
		"-i", inputPath,
		"-ss", formatTime(startSeconds),
		"-t", formatTime(durationSeconds),
		"-c", "copy", // Copia sin recodificar (más rápido)
		"-avoid_negative_ts", "make_zero",
		"-y", // Sobrescribir si existe
		outputPath,
	)

	cmd.Stdout = nil
	cmd.Stderr = nil

	return cmd.Run()
}

// getVideoDuration obtiene la duración del video en segundos
func getVideoDuration(inputPath string) (float64, error) {
	ffprobeCmd := downloader.GetFFprobeCommand() // Usar función del downloader

	cmd := exec.Command(ffprobeCmd,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "csv=p=0",
		inputPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	durationStr := strings.TrimSpace(string(output))
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, err
	}

	return duration, nil
}

// checkFFmpeg verifica si FFmpeg está disponible
func checkFFmpeg() error {
	// Usar las funciones del downloader para verificar FFmpeg
	return downloader.CheckAndInstallFFmpeg()
}

// formatTime formatea segundos a formato HH:MM:SS para FFmpeg
func formatTime(seconds float64) string {
	duration := time.Duration(seconds * float64(time.Second))
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	secs := int(duration.Seconds()) % 60
	millisecs := int(duration.Nanoseconds()/1000000) % 1000

	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, secs, millisecs)
}

// isVideoFile verifica si el archivo tiene una extensión de video válida
func isVideoFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	videoExts := []string{".mp4", ".avi", ".mkv", ".mov", ".wmv", ".flv", ".webm", ".m4v", ".3gp", ".mpg", ".mpeg"}

	for _, validExt := range videoExts {
		if ext == validExt {
			return true
		}
	}
	return false
}

// respondWithError envía una respuesta de error en formato JSON
func respondWithError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := FragmentResponse{
		Status: "error",
		Error:  message,
	}

	json.NewEncoder(w).Encode(response)
}
