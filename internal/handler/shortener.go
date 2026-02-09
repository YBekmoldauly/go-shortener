package handler

import (
	"crypto/rand"
	"io"
	"net/http"
	"strings"
)

type Repo interface {
	Save(id, original string) bool
	Get(id string) (string, bool)
}

type Shortener struct {
	repo    Repo
	baseURL string
}

func NewShortener(repo Repo, baseURL string) *Shortener {
	return &Shortener{
		repo:    repo,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (h *Shortener) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// POST /
	if r.Method == http.MethodPost && path == "/" {
		h.handlePost(w, r)
		return
	}

	// GET /{id}
	if r.Method == http.MethodGet && path != "/" {
		h.handleGet(w, r)
		return
	}

	// 400
	http.Error(w, "bad request", http.StatusBadRequest)
}

func (h *Shortener) handlePost(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if ct != "" && !strings.HasPrefix(ct, "text/plain") {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1MB
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	original := strings.TrimSpace(string(body))
	if original == "" || !looksLikeURL(original) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var id string
	for i := 0; i < 10; i++ {
		id = genID(8)
		if h.repo.Save(id, original) {
			break
		}
		if i == 9 {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
	}

	short := h.baseURL + "/" + id

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte(short))
}

func (h *Shortener) handleGet(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/"))
	if id == "" || strings.Contains(id, "/") {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	original, ok := h.repo.Get(id)
	if !ok {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	w.Header().Set("Location", original)
	w.WriteHeader(http.StatusTemporaryRedirect) // 307
}

func looksLikeURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func genID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)

	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out)
}
