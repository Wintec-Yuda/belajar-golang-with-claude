package todo

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"belajar-golang/a10-siap-produksi/middleware"
)

// Handler hanya mengurus HTTP: baca request, panggil service, tulis response.
// Tidak ada aturan bisnis dan tidak ada akses data langsung di sini.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// BARU: Daftarkan memasang semua route fitur ini ke mux.
// Huruf besar = exported, jadi bisa dipanggil dari package main.
func (h *Handler) Daftarkan(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", h.daftar)
	mux.HandleFunc("GET /todos/{id}", h.detail)
	mux.HandleFunc("POST /todos", h.tambah)
	mux.HandleFunc("PUT /todos/{id}", h.ubah)
	mux.HandleFunc("DELETE /todos/{id}", h.hapus)
}

func kirimJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("gagal menulis JSON:", err)
	}
}

func kirimError(w http.ResponseWriter, status int, pesan string) {
	kirimJSON(w, status, map[string]string{"error": pesan})
}

// BARU: SATU tempat yang menerjemahkan error service jadi status HTTP.
// Handler lain cukup memanggil kirimErrorService(w, r, err).
func kirimErrorService(w http.ResponseWriter, r *http.Request, err error) {
	var ev *ErrValidasi
	switch {
	case errors.Is(err, ErrNotFound):
		kirimError(w, http.StatusNotFound, ErrNotFound.Error())
	case errors.As(err, &ev):
		kirimError(w, http.StatusBadRequest, ev.Pesan)
	default:
		// Error tak terduga: catat detailnya di log, jangan bocorkan ke klien.
		// BARU: log menyertakan ID request yang diambil dari context (diisi middleware),
		// jadi baris ini bisa dicocokkan dengan baris log request yang sama.
		log.Printf("[%s] error tak terduga: %v", middleware.IDDari(r.Context()), err)
		kirimError(w, http.StatusInternalServerError, "terjadi kesalahan di server")
	}
}

func ambilID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		kirimError(w, http.StatusBadRequest, "id harus berupa angka")
		return 0, false
	}
	return id, true
}

func bacaInput(w http.ResponseWriter, r *http.Request) (Input, bool) {
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		kirimError(w, http.StatusBadRequest, "body bukan JSON yang valid")
		return in, false
	}
	return in, true
}

func (h *Handler) daftar(w http.ResponseWriter, r *http.Request) {
	// BARU: r.Context() dibawa sampai ke query database. Kalau klien memutus koneksi,
	// context ini dibatalkan dan query ikut berhenti.
	todos, err := h.svc.Daftar(r.Context())
	if err != nil {
		kirimErrorService(w, r, err)
		return
	}
	kirimJSON(w, http.StatusOK, todos)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilID(w, r)
	if !ok {
		return
	}
	t, err := h.svc.Detail(r.Context(), id)
	if err != nil {
		kirimErrorService(w, r, err)
		return
	}
	kirimJSON(w, http.StatusOK, t)
}

func (h *Handler) tambah(w http.ResponseWriter, r *http.Request) {
	in, ok := bacaInput(w, r)
	if !ok {
		return
	}
	baru, err := h.svc.Tambah(r.Context(), in)
	if err != nil {
		kirimErrorService(w, r, err)
		return
	}
	w.Header().Set("Location", "/todos/"+strconv.Itoa(baru.ID))
	kirimJSON(w, http.StatusCreated, baru)
}

func (h *Handler) ubah(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilID(w, r)
	if !ok {
		return
	}
	in, ok := bacaInput(w, r)
	if !ok {
		return
	}
	t, err := h.svc.Ubah(r.Context(), id, in)
	if err != nil {
		kirimErrorService(w, r, err)
		return
	}
	kirimJSON(w, http.StatusOK, t)
}

func (h *Handler) hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Hapus(r.Context(), id); err != nil {
		kirimErrorService(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
