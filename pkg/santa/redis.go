package santa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

var httpClient = &http.Client{Timeout: 8 * time.Second}

func firstEnv(names ...string) string {
	for _, n := range names {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}

// cmd ejecuta un comando de Redis por la API REST de Upstash: POST con ["SET","k","v"].
func cmd(args ...any) (json.RawMessage, error) {
	base := firstEnv("KV_REST_API_URL", "UPSTASH_REDIS_REST_URL")
	token := firstEnv("KV_REST_API_TOKEN", "UPSTASH_REDIS_REST_TOKEN")
	if base == "" || token == "" {
		return nil, errors.New("falta conectar la base de datos (KV_REST_API_URL y KV_REST_API_TOKEN)")
	}
	body, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, base, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("respuesta inválida de la base de datos: %w", err)
	}
	if out.Error != "" {
		return nil, errors.New(out.Error)
	}
	return out.Result, nil
}

func isNull(r json.RawMessage) bool {
	return len(r) == 0 || string(r) == "null"
}

// getJSON lee una clave guardada como JSON. Devuelve false si no existe.
func getJSON(key string, v any) (bool, error) {
	r, err := cmd("GET", key)
	if err != nil {
		return false, err
	}
	if isNull(r) {
		return false, nil
	}
	var s string
	if err := json.Unmarshal(r, &s); err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(s), v)
}

func setJSON(key string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = cmd("SET", key, string(b))
	return err
}

// setnxJSON guarda solo si la clave no existe. Devuelve true si la guardó.
func setnxJSON(key string, v any) (bool, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return false, err
	}
	r, err := cmd("SET", key, string(b), "NX")
	if err != nil {
		return false, err
	}
	return !isNull(r), nil
}

func del(keys ...string) error {
	args := []any{"DEL"}
	for _, k := range keys {
		args = append(args, k)
	}
	_, err := cmd(args...)
	return err
}

func hgetall(key string) (map[string]string, error) {
	r, err := cmd("HGETALL", key)
	out := map[string]string{}
	if err != nil || isNull(r) {
		return out, err
	}
	var flat []string
	if err := json.Unmarshal(r, &flat); err != nil {
		return out, err
	}
	for i := 0; i+1 < len(flat); i += 2 {
		out[flat[i]] = flat[i+1]
	}
	return out, nil
}

func hsetnx(key, field, value string) (bool, error) {
	r, err := cmd("HSETNX", key, field, value)
	if err != nil {
		return false, err
	}
	return string(r) == "1", nil
}
