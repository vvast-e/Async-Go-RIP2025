package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"time"
)

const (
	ASYNC_TOKEN       = "8bytekey"
	DEFAULT_BASE_URL  = "http://localhost:8000/api"
	DEFAULT_DELAY_MIN = 5
	DEFAULT_DELAY_MAX = 10
)

type ProcessRequest struct {
	RequestID int     `json:"request_id"`
	CometID   int     `json:"comet_id"`
	CoordsX   float64 `json:"coords_x"`
	CoordsY   float64 `json:"coords_y"`
	CoordsZ   float64 `json:"coords_z"`
	KX        float64 `json:"k_x"`
	KY        float64 `json:"k_y"`
	KZ        float64 `json:"k_z"`
}

type AsyncResultRequest struct {
	Status     string   `json:"status"`
	CometID    int      `json:"comet_id"`
	DistanceAU *float64 `json:"distance_au,omitempty"`
}

func calculateDistance(coordsX, coordsY, coordsZ, kx, ky, kz float64) float64 {
	dx := coordsX - kx
	dy := coordsY - ky
	dz := coordsZ - kz
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func main() {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = DEFAULT_BASE_URL
	}

	http.HandleFunc("/process", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Received request: Method=%s, Path=%s, RemoteAddr=%s", r.Method, r.URL.Path, r.RemoteAddr)

		if r.Method != http.MethodPost {
			log.Printf("Method not allowed: %s", r.Method)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req ProcessRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("Error decoding request: %v", err)
			http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
			return
		}

		log.Printf("Parsed request: RequestID=%d, CometID=%d", req.RequestID, req.CometID)

		if req.RequestID == 0 {
			log.Printf("Missing request_id")
			http.Error(w, "request_id is required", http.StatusBadRequest)
			return
		}

		if req.CometID == 0 {
			log.Printf("Missing comet_id")
			http.Error(w, "comet_id is required", http.StatusBadRequest)
			return
		}

		log.Printf("Accepting request %d for comet %d", req.RequestID, req.CometID)
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":     "accepted",
			"request_id": req.RequestID,
			"comet_id":   req.CometID,
		})

		go processAsync(baseURL, req)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Async service starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func processAsync(baseURL string, req ProcessRequest) {
	delayMin := DEFAULT_DELAY_MIN
	delayMax := DEFAULT_DELAY_MAX

	rand.Seed(time.Now().UnixNano())
	delaySeconds := delayMin + rand.Intn(delayMax-delayMin+1)
	log.Printf("Processing request %d, comet %d, delay: %d seconds", req.RequestID, req.CometID, delaySeconds)
	time.Sleep(time.Duration(delaySeconds) * time.Second)

	status := "completed"
	dist := calculateDistance(req.CoordsX, req.CoordsY, req.CoordsZ, req.KX, req.KY, req.KZ)
	distanceAU := &dist

	log.Printf("Request %d, comet %d processed, result: %s, distance_au = %.3f (coords: %.3f,%.3f,%.3f -> k: %.3f,%.3f,%.3f)",
		req.RequestID, req.CometID, status, dist, req.CoordsX, req.CoordsY, req.CoordsZ, req.KX, req.KY, req.KZ)

	asyncResultURL := fmt.Sprintf("%s/distance/%d/async-result/", baseURL, req.RequestID)
	payload := AsyncResultRequest{
		Status:     status,
		CometID:    req.CometID,
		DistanceAU: distanceAU,
	}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling payload: %v", err)
		return
	}

	httpReq, err := http.NewRequest("PUT", asyncResultURL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Async-Token", ASYNC_TOKEN)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("Error calling main service: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Main service returned status %d", resp.StatusCode)
		return
	}

	log.Printf("Successfully updated request %d, comet %d with status %s", req.RequestID, req.CometID, status)
}
