package downloader

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ProgressTracker maneja el seguimiento del progreso de descarga
type ProgressTracker struct {
	URL        string
	Title      string
	Progress   float64
	Speed      string
	ETA        string
	Status     string
	mutex      sync.RWMutex
	lastUpdate time.Time
}

// ProgressManager gestiona múltiples descargas
type ProgressManager struct {
	trackers map[string]*ProgressTracker
	mutex    sync.RWMutex
	active   bool
}

var globalProgressManager = &ProgressManager{
	trackers: make(map[string]*ProgressTracker),
	active:   true,
}

// NewProgressTracker crea un nuevo tracker de progreso
func NewProgressTracker(url string) *ProgressTracker {
	tracker := &ProgressTracker{
		URL:        url,
		Status:     "Iniciando...",
		lastUpdate: time.Now(),
	}

	globalProgressManager.mutex.Lock()
	globalProgressManager.trackers[url] = tracker
	globalProgressManager.mutex.Unlock()

	return tracker
}

// UpdateProgress actualiza el progreso del tracker
func (pt *ProgressTracker) UpdateProgress(progress float64, speed, eta string) {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()

	pt.Progress = progress
	pt.Speed = speed
	pt.ETA = eta
	pt.Status = "Descargando..."
	pt.lastUpdate = time.Now()
}

// SetTitle establece el título del video
func (pt *ProgressTracker) SetTitle(title string) {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()
	pt.Title = title
}

// SetCompleted marca la descarga como completada
func (pt *ProgressTracker) SetCompleted() {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()
	pt.Status = "Completado"
	pt.Progress = 100.0
}

// SetError marca la descarga con error
func (pt *ProgressTracker) SetError(err string) {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()
	pt.Status = fmt.Sprintf("Error: %s", err)
}

// Remove elimina el tracker del manager
func (pt *ProgressTracker) Remove() {
	globalProgressManager.mutex.Lock()
	delete(globalProgressManager.trackers, pt.URL)
	globalProgressManager.mutex.Unlock()
}

// StartProgressDisplay inicia la visualización del progreso
func StartProgressDisplay() {
	go func() {
		for globalProgressManager.active {
			displayProgress()
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

// StopProgressDisplay detiene la visualización del progreso
func StopProgressDisplay() {
	globalProgressManager.active = false
}

// displayProgress muestra el progreso actual de todas las descargas
func displayProgress() {
	globalProgressManager.mutex.RLock()
	defer globalProgressManager.mutex.RUnlock()

	if len(globalProgressManager.trackers) == 0 {
		return
	}

	// Limpiar pantalla (mover cursor al inicio)
	clearScreen()

	fmt.Println("🎥 DESCARGADOR DE YOUTUBE - ESTADO DE DESCARGAS")
	fmt.Println(strings.Repeat("=", 80))

	for _, tracker := range globalProgressManager.trackers {
		tracker.mutex.RLock()

		// Formatear título
		title := tracker.Title
		if title == "" {
			title = "Obteniendo información..."
		}
		if len(title) > 50 {
			title = title[:47] + "..."
		}

		// Crear barra de progreso
		barWidth := 30
		completed := int(tracker.Progress / 100.0 * float64(barWidth))
		bar := strings.Repeat("█", completed) + strings.Repeat("░", barWidth-completed)

		// Mostrar información
		fmt.Printf("📹 %s\n", title)
		fmt.Printf("   [%s] %.1f%%", bar, tracker.Progress)

		if tracker.Speed != "" {
			fmt.Printf(" | %s", tracker.Speed)
		}
		if tracker.ETA != "" && tracker.ETA != "N/A" {
			fmt.Printf(" | ETA: %s", tracker.ETA)
		}

		fmt.Printf(" | %s\n", tracker.Status)
		fmt.Printf("   🔗 %s\n\n", shortenURL(tracker.URL))

		tracker.mutex.RUnlock()
	}

	fmt.Printf("Total de descargas activas: %d\n", len(globalProgressManager.trackers))
	fmt.Println(strings.Repeat("=", 80))
}

// shortenURL acorta una URL para mostrarla
func shortenURL(url string) string {
	if len(url) <= 60 {
		return url
	}
	return url[:30] + "..." + url[len(url)-27:]
}

// executeWithProgress ejecuta un comando con seguimiento de progreso
func executeWithProgress(cmd *exec.Cmd, tracker *ProgressTracker) error {
	// Configurar pipes para capturar la salida
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	// Iniciar el comando
	if err := cmd.Start(); err != nil {
		return err
	}

	// Crear scanner para leer la salida
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			parseProgressLine(line, tracker)
		}
	}()

	// También leer stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			parseProgressLine(line, tracker)
		}
	}()

	// Esperar a que termine el comando
	return cmd.Wait()
}

// parseProgressLine parsea las líneas de salida de yt-dlp para extraer el progreso
func parseProgressLine(line string, tracker *ProgressTracker) {
	// Expresión regular para capturar el progreso
	progressRegex := regexp.MustCompile(`(?i)\[download\]\s+(\d{1,3}\.\d)% of\s+([\d\.]+[KMG]?i?B) at\s+([\d\.]+[KMG]?i?B/s) ETA (\d{2}:\d{2}|N/A?)`)

	matches := progressRegex.FindStringSubmatch(line)
	if len(matches) == 5 {
		// Actualizar valores del progreso
		percentStr := matches[1]
		speed := matches[3]
		eta := matches[4]

		var percent float64
		fmt.Sscanf(percentStr, "%f", &percent)

		tracker.UpdateProgress(percent, speed, eta)
		return
	}

	// Capturar título del video
	if strings.Contains(line, "[download] Destination:") {
		// Extraer nombre del archivo
		parts := strings.Split(line, ":")
		if len(parts) > 1 {
			filename := strings.TrimSpace(parts[1])
			tracker.SetTitle(filename)
		}
	}

	// Intentar extraer título del video si no se ha establecido
	if tracker.Title == "" && strings.Contains(line, "] ") && !strings.Contains(line, "[download]") {
		if idx := strings.Index(line, "] "); idx != -1 {
			title := strings.TrimSpace(line[idx+2:])
			if !strings.Contains(title, "%") && len(title) > 10 {
				tracker.SetTitle(title)
			}
		}
	}
}

func clearScreen() {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		_ = cmd.Run()
	default:
		fmt.Print("\033[H\033[2J")
	}
}
