package models

// Generator - об'єкт енергосистеми: генератор електроенергії
type Generator struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	PowerMW     float64 `json:"power_mw"`
	Type        string  `json:"type"` // thermal, hydro, solar, wind
	Location    string  `json:"location"`
	IsActive    bool    `json:"is_active"`
}

// Network - об'єкт енергосистеми: електрична мережа
type Network struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	VoltageKV    float64 `json:"voltage_kv"`
	LengthKM     float64 `json:"length_km"`
	MaxLoadMW    float64 `json:"max_load_mw"`
}

// Consumer - об'єкт енергосистеми: споживач електроенергії
type Consumer struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	PowerMW      float64 `json:"power_mw"`
	Category     string  `json:"category"` // industrial, residential, commercial
	NetworkID    string  `json:"network_id"`
}

// Sensor - об'єкт енергосистеми: датчик/лічильник
type Sensor struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"` // power, voltage, current, temperature
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	ObjectID    string  `json:"object_id"`
}

// APIResponse - уніфікована структура відповіді JSON
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}
