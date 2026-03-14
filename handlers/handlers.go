package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"pw-04tv-21-pmm/models"
)

// Storage - in-memory зберігання об'єктів
type Storage struct {
	Generators map[string]models.Generator
	Networks   map[string]models.Network
	Consumers  map[string]models.Consumer
	Sensors    map[string]models.Sensor
}

// NewStorage - створення нового сховища
func NewStorage() *Storage {
	return &Storage{
		Generators: make(map[string]models.Generator),
		Networks:   make(map[string]models.Network),
		Consumers:  make(map[string]models.Consumer),
		Sensors:    make(map[string]models.Sensor),
	}
}

// JSON helpers
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, errMsg string) {
	writeJSON(w, status, models.APIResponse{
		Success: false,
		Error:   errMsg,
	})
}

func writeSuccess(w http.ResponseWriter, status int, data interface{}, message string) {
	resp := models.APIResponse{Success: true, Data: data}
	if message != "" {
		resp.Message = message
	}
	writeJSON(w, status, resp)
}

// APIHandler - головний обробник API
func APIHandler(storage *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if !strings.HasPrefix(path, "/api/") {
			writeError(w, http.StatusNotFound, "Unknown endpoint")
			return
		}

		// /api/generators, /api/generators/:id
		pathParts := strings.Split(strings.TrimPrefix(path, "/api/"), "/")
		resource := pathParts[0]
		id := ""
		if len(pathParts) > 1 {
			id = pathParts[1]
		}

		switch resource {
		case "generators":
			handleGenerators(w, r, storage, id)
		case "networks":
			handleNetworks(w, r, storage, id)
		case "consumers":
			handleConsumers(w, r, storage, id)
		case "sensors":
			handleSensors(w, r, storage, id)
		default:
			writeError(w, http.StatusNotFound, "Resource not found: "+resource)
		}
	}
}

// --- GENERATORS ---
func handleGenerators(w http.ResponseWriter, r *http.Request, s *Storage, id string) {
	switch r.Method {
	case http.MethodGet:
		if id == "" {
			list := make([]models.Generator, 0, len(s.Generators))
			for _, g := range s.Generators {
				list = append(list, g)
			}
			writeSuccess(w, http.StatusOK, list, "")
		} else {
			if g, ok := s.Generators[id]; ok {
				writeSuccess(w, http.StatusOK, g, "")
			} else {
				writeError(w, http.StatusNotFound, "Generator not found")
			}
		}
	case http.MethodPost:
		var g models.Generator
		if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}
		if g.ID == "" {
			writeError(w, http.StatusBadRequest, "Field 'id' is required")
			return
		}
		if _, exists := s.Generators[g.ID]; exists {
			writeError(w, http.StatusConflict, "Generator already exists")
			return
		}
		s.Generators[g.ID] = g
		writeSuccess(w, http.StatusCreated, g, "Generator created")
	case http.MethodDelete:
		if id == "" {
			writeError(w, http.StatusBadRequest, "ID required for DELETE")
			return
		}
		if _, ok := s.Generators[id]; ok {
			delete(s.Generators, id)
			writeSuccess(w, http.StatusOK, nil, "Generator deleted")
		} else {
			writeError(w, http.StatusNotFound, "Generator not found")
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// --- NETWORKS ---
func handleNetworks(w http.ResponseWriter, r *http.Request, s *Storage, id string) {
	switch r.Method {
	case http.MethodGet:
		if id == "" {
			list := make([]models.Network, 0, len(s.Networks))
			for _, n := range s.Networks {
				list = append(list, n)
			}
			writeSuccess(w, http.StatusOK, list, "")
		} else {
			if n, ok := s.Networks[id]; ok {
				writeSuccess(w, http.StatusOK, n, "")
			} else {
				writeError(w, http.StatusNotFound, "Network not found")
			}
		}
	case http.MethodPost:
		var n models.Network
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}
		if n.ID == "" {
			writeError(w, http.StatusBadRequest, "Field 'id' is required")
			return
		}
		if _, exists := s.Networks[n.ID]; exists {
			writeError(w, http.StatusConflict, "Network already exists")
			return
		}
		s.Networks[n.ID] = n
		writeSuccess(w, http.StatusCreated, n, "Network created")
	case http.MethodDelete:
		if id == "" {
			writeError(w, http.StatusBadRequest, "ID required for DELETE")
			return
		}
		if _, ok := s.Networks[id]; ok {
			delete(s.Networks, id)
			writeSuccess(w, http.StatusOK, nil, "Network deleted")
		} else {
			writeError(w, http.StatusNotFound, "Network not found")
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// --- CONSUMERS ---
func handleConsumers(w http.ResponseWriter, r *http.Request, s *Storage, id string) {
	switch r.Method {
	case http.MethodGet:
		if id == "" {
			list := make([]models.Consumer, 0, len(s.Consumers))
			for _, c := range s.Consumers {
				list = append(list, c)
			}
			writeSuccess(w, http.StatusOK, list, "")
		} else {
			if c, ok := s.Consumers[id]; ok {
				writeSuccess(w, http.StatusOK, c, "")
			} else {
				writeError(w, http.StatusNotFound, "Consumer not found")
			}
		}
	case http.MethodPost:
		var c models.Consumer
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}
		if c.ID == "" {
			writeError(w, http.StatusBadRequest, "Field 'id' is required")
			return
		}
		if _, exists := s.Consumers[c.ID]; exists {
			writeError(w, http.StatusConflict, "Consumer already exists")
			return
		}
		s.Consumers[c.ID] = c
		writeSuccess(w, http.StatusCreated, c, "Consumer created")
	case http.MethodDelete:
		if id == "" {
			writeError(w, http.StatusBadRequest, "ID required for DELETE")
			return
		}
		if _, ok := s.Consumers[id]; ok {
			delete(s.Consumers, id)
			writeSuccess(w, http.StatusOK, nil, "Consumer deleted")
		} else {
			writeError(w, http.StatusNotFound, "Consumer not found")
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// --- SENSORS ---
func handleSensors(w http.ResponseWriter, r *http.Request, s *Storage, id string) {
	switch r.Method {
	case http.MethodGet:
		if id == "" {
			list := make([]models.Sensor, 0, len(s.Sensors))
			for _, sen := range s.Sensors {
				list = append(list, sen)
			}
			writeSuccess(w, http.StatusOK, list, "")
		} else {
			if sen, ok := s.Sensors[id]; ok {
				writeSuccess(w, http.StatusOK, sen, "")
			} else {
				writeError(w, http.StatusNotFound, "Sensor not found")
			}
		}
	case http.MethodPost:
		var sen models.Sensor
		if err := json.NewDecoder(r.Body).Decode(&sen); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}
		if sen.ID == "" {
			writeError(w, http.StatusBadRequest, "Field 'id' is required")
			return
		}
		if _, exists := s.Sensors[sen.ID]; exists {
			writeError(w, http.StatusConflict, "Sensor already exists")
			return
		}
		s.Sensors[sen.ID] = sen
		writeSuccess(w, http.StatusCreated, sen, "Sensor created")
	case http.MethodDelete:
		if id == "" {
			writeError(w, http.StatusBadRequest, "ID required for DELETE")
			return
		}
		if _, ok := s.Sensors[id]; ok {
			delete(s.Sensors, id)
			writeSuccess(w, http.StatusOK, nil, "Sensor deleted")
		} else {
			writeError(w, http.StatusNotFound, "Sensor not found")
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
