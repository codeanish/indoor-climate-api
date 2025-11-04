package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	_ "github.com/lib/pq"
)

type Sensor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SensorData struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
}

var (
	db           *sql.DB
	influxClient influxdb2.Client
	influxOrg    string
	influxBucket string
)

func initPostgres() *sql.DB {
	host := getEnv("PG_HOST", "localhost")
	port := getEnv("PG_PORT", "5432")
	user := getEnv("PG_USER", "postgres")
	pass := getEnv("PG_PASSWORD", "postgres")
	name := getEnv("PG_DB", "sensors_db")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, name)

	var db *sql.DB
	var err error

	for i := 1; i <= 10; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil && db.Ping() == nil {
			log.Println("✅ Connected to PostgreSQL")
			return db
		}
		log.Printf("⏳ Waiting for PostgreSQL... (%d/10)", i)
		time.Sleep(3 * time.Second)
	}

	log.Fatalf("❌ PostgreSQL not reachable after retries: %v", err)
	return nil
}

func initInflux() influxdb2.Client {
	url := getEnv("INFLUX_URL", "http://localhost:8086")
	token := getEnv("INFLUX_TOKEN", "")
	influxOrg = getEnv("INFLUX_ORG", "my-org")
	influxBucket = getEnv("INFLUX_BUCKET", "sensors")

	client := influxdb2.NewClient(url, token)
	log.Println("✅ Connected to InfluxDB")
	return client
}

func main() {
	db = initPostgres()
	defer db.Close()

	influxClient = initInflux()
	defer influxClient.Close()

	r := mux.NewRouter()
	r.HandleFunc("/sensors", getSensorsHandler).Methods("GET")
	r.HandleFunc("/sensors", createSensorHandler).Methods("POST")
	r.HandleFunc("/sensors/{id}/data", postSensorDataHandler).Methods("POST")
	r.HandleFunc("/healthz", healthzHandler).Methods("GET")

	port := getEnv("API_PORT", "8080")
	log.Printf("🚀 Server running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// --- Handlers ---

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func getSensorsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name FROM sensors")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var sensors []Sensor
	for rows.Next() {
		var s Sensor
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sensors = append(sensors, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sensors)
}

func createSensorHandler(w http.ResponseWriter, r *http.Request) {
	var sensor Sensor
	if err := json.NewDecoder(r.Body).Decode(&sensor); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec("INSERT INTO sensors (id, name) VALUES ($1, $2)", sensor.ID, sensor.Name)
	if err != nil {
		http.Error(w, "Failed to insert sensor: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sensor)
}

func postSensorDataHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sensors WHERE id = $1)", id).Scan(&exists)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Sensor not found", http.StatusNotFound)
		return
	}

	var data SensorData
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeAPI := influxClient.WriteAPIBlocking(influxOrg, influxBucket)
	p := influxdb2.NewPointWithMeasurement("sensor_data").
		AddTag("sensor_id", id).
		AddField("temperature", data.Temperature).
		AddField("humidity", data.Humidity)

	if err := writeAPI.WritePoint(r.Context(), p); err != nil {
		log.Println("Error writing to InfluxDB:", err)
		http.Error(w, "Failed to write data", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Data received for sensor %s", id)
}

// --- Utility: Get environment variable or fallback ---
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
