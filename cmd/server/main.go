package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	

	"merapar-media-platform/internal/analyzer"
	"merapar-media-platform/internal/database"
	"merapar-media-platform/internal/telemetry"
)

// Variables globales para compartir los servicios
var dbMgr *database.DBManager
var videoProcessor *analyzer.VideoAnalyzer

func main() {
	fmt.Println("=== Merapar Media Platform: API REST & Database Engine ===")

	// 1. Inicializar la Base de Datos
	var err error
	dbMgr, err = database.InitDB("./merapar.db")
	if err != nil {
		log.Fatalf("Error al inicializar la BD: %v", err)
	}
	defer dbMgr.Conn.Close()

	// 2. Inicializar el Analizador de Video
	videoProcessor = analyzer.NewVideoAnalyzer()

	// 3. Inicializar e Iniciar Componente IoT en Background
	telemetryService := telemetry.NewTelemetryInbound()
	metricChannel := make(chan telemetry.DeviceMetric, 100)
	stopIoTChannel := make(chan bool)

	go telemetryService.StreamMetrics(metricChannel, stopIoTChannel)

	// Goroutine que escucha el canal IoT y guarda alertas críticas en la BD
	go func() {
		for metric := range metricChannel {
			if metric.BufferTime > 3.0 {
				fmt.Printf("[⚠️ ALERTA IoT] Dispositivo %s con problemas. Guardando en BD...\n", metric.DeviceID)
				err := dbMgr.SaveIoTAlert(metric.DeviceID, metric.DeviceType, metric.CPULoad, metric.BufferTime)
				if err != nil {
					fmt.Printf("[ERROR DB] No se pudo guardar alerta: %v\n", err)
				}
			}
		}
	}()

	// 4. Configurar las rutas de la API HTTP
	http.HandleFunc("/api/process-video", handleProcessVideo)
	
	// Puerto de escucha de nuestro servidor
	port := ":8081"
	fmt.Printf("[🌐 SERVER] Servidor HTTP corriendo en http://localhost%s\n", port)
	fmt.Println("[🚀] Presiona Ctrl+C para detener el sistema\n")
	
	// Iniciamos el servidor (Este comando bloquea y mantiene el programa vivo)
	log.Fatal(http.ListenAndServe(port, nil))
}

// Handler HTTP para procesar videos mediante POST
func handleProcessVideo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido. Usa POST", http.StatusMethodNotAllowed)
		return
	}

	// Decodificar el JSON recibido de la petición
	var input videoInputJSON
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Convertir al formato que entiende nuestro analyzer
	v := analyzer.Video{
		ID:       input.ID,
		FileName: input.FileName,
		Duration: input.Duration,
	}

	fmt.Printf("[🎬 API] Petición recibida para analizar: %s. Procesando de forma síncrona...\n", v.FileName)
	
	// Ejecutar la IA
	result := videoProcessor.ProcessVideo(v)
	labelsStr := strings.Join(result.Labels, ", ")

	// Guardar el resultado en la Base de Datos
	err = dbMgr.SaveIAResult(result.VideoID, v.FileName, labelsStr, result.Confidence)
	if err != nil {
		fmt.Printf("[ERROR DB] Error al guardar resultado de IA: %v\n", err)
	} else {
		fmt.Println("[💾 DB] Resultado de IA guardado exitosamente.")
	}

	// Responder al cliente HTTP con el resultado en JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// Estructura auxiliar para leer el JSON de entrada
type videoInputJSON struct {
	ID       string `json:"id"`
	FileName string `json:"file_name"`
	Duration int    `json:"duration"`
}
