package telemetry

import (
	"math/rand"
	"time"
)

// DeviceMetric representa los datos de salud que envía un dispositivo de streaming (IoT)
type DeviceMetric struct {
	DeviceID  string    `json:"device_id"`
	DeviceType string   `json:"device_type"` // SmartTV, Mobile, Web
	CPULoad    float64   `json:"cpu_load"`
	BufferTime float64   `json:"buffer_time"` // Tiempo de carga en segundos
	Timestamp  time.Time `json:"timestamp"`
}

// TelemetryInbound simula la llegada constante de datos IoT
type TelemetryInbound struct{}

func NewTelemetryInbound() *TelemetryInbound {
	return &TelemetryInbound{}
}

// StreamMetrics genera métricas de dispositivos de forma continua y las envía a un canal
func (ti *TelemetryInbound) StreamMetrics(metricChan chan<- DeviceMetric, stopChan <-chan bool) {
	deviceTypes := []string{"SmartTV", "Mobile", "Web-Player", "Set-Top-Box"}
	rand.Seed(time.Now().UnixNano())

	for {
		select {
		case <-stopChan:
			// Si recibimos la señal de parada, cerramos el canal y salimos
			close(metricChan)
			return
		default:
			// Simula que un dispositivo aleatorio envía datos cada 300 milisegundos
			time.Sleep(300 * time.Millisecond)

			metric := DeviceMetric{
				DeviceID:   string(rune(65 + rand.Intn(26))) + "-dev-" + string(rune(48 + rand.Intn(10))), // ID Aleatorio
				DeviceType: deviceTypes[rand.Intn(len(deviceTypes))],
				CPULoad:    10.0 + rand.Float64()*80.0,
				BufferTime: rand.Float64() * 4.5,
				Timestamp:  time.Now(),
			}

			// Enviamos la métrica al canal de procesamiento
			metricChan <- metric
		}
	}
}
