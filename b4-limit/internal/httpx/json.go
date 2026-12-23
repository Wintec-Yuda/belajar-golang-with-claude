// Package httpx: peralatan HTTP yang tidak tahu apa-apa soal todo.
package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maksBody = 1 << 20 // 1 MB

// JSON meng-encode ke buffer DULU: kalau gagal, klien mendapat 500, bukan 200 yang terpotong.
func JSON(w http.ResponseWriter, status int, v any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"gagal membuat response"}}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

type errorBody struct {
	Code    string            `json:"code"` // untuk dibaca program
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func Error(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	JSON(w, status, map[string]errorBody{"error": {code, message, fields}})
}

// Decode membaca body JSON dengan ketat. Jika gagal, response error sudah ditulis.
func Decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		Error(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "gunakan Content-Type: application/json", nil)
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maksBody)) // batasi ukuran
	dec.DisallowUnknownFields()                                      // salah ketik nama field = error

	err := dec.Decode(dst)
	if err == nil {
		// Harus tepat SATU nilai JSON, tidak boleh ada sisa.
		if err = dec.Decode(&struct{}{}); errors.Is(err, io.EOF) {
			return true
		}
		if err == nil {
			err = errors.New("lebih dari satu nilai JSON")
		}
	}

	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		Error(w, http.StatusRequestEntityTooLarge, "body_too_large", "body maksimal 1 MB", nil)
		return false
	}
	Error(w, http.StatusBadRequest, "invalid_json", "body bukan JSON yang valid", nil)
	return false
}
