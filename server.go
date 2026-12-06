package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Server struct {
	mu   sync.Mutex
	dir  string
	now  func() time.Time
	unit time.Duration
}
type Player struct {
	Recovery *time.Time     `json:"recover_until"`
	Active   *Trip          `json:"active"`
	Reports  []Report       `json:"reports"`
	XP       int            `json:"experience"`
	Health   int            `json:"health"`
	Money    int            `json:"money"`
	Gear     map[string]int `json:"gear"`
	Stock    map[string]int `json:"stock"`
}

func fresh() Player {
	p := Player{Reports: []Report{}, Health: 100, Money: 18, Gear: map[string]int{}, Stock: map[string]int{}}
	for id, item := range items {
		if item.Price <= 10 {
			p.Gear[id] = 3
		}
	}
	return p
}
func (s *Server) file(token string) string {
	return filepath.Join(s.dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(token))))
}
func save(path string, p Player) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".pending-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(p)
	if e == nil {
		e = f.Sync()
	}
	c := f.Close()
	if e != nil {
		return e
	}
	if c != nil {
		return c
	}
	return os.Rename(f.Name(), path)
}
func reply(w http.ResponseWriter, n int, v any)     { w.WriteHeader(n); _ = json.NewEncoder(w).Encode(v) }
func fail(w http.ResponseWriter, n int, msg string) { reply(w, n, map[string]string{"error": msg}) }
func storageErr(w http.ResponseWriter, e error) {
	log.Printf("storage: %v", e)
	fail(w, 500, "Хранилище недоступно")
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		b, e := io.ReadAll(r.Body)
		if e != nil {
			fail(w, 400, "Некорректное тело запроса")
			return
		}
		r.Body = io.NopCloser(strings.NewReader(string(b)))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	route := r.Method + " " + r.URL.Path
	if route == "POST /api/guests" {
		var key [32]byte
		if _, e := rand.Read(key[:]); e != nil {
			storageErr(w, e)
			return
		}
		token := hex.EncodeToString(key[:])
		if e := save(s.file(token), fresh()); e != nil {
			storageErr(w, e)
			return
		}
		reply(w, 201, map[string]string{"token": token})
		return
	}
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || len(token) != 64 {
		fail(w, 401, "Нужен токен гостя")
		return
	}
	path := s.file(token)
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		fail(w, 401, "Неизвестный гость")
		return
	}
	var p Player
	if e == nil {
		e = json.Unmarshal(b, &p)
	}
	if e != nil {
		storageErr(w, e)
		return
	}
	now := s.now().UTC()
	if settle(&p, now) {
		if e := save(path, p); e != nil {
			storageErr(w, e)
			return
		}
	}
	persist := func(status int, data any) {
		if e := save(path, p); e != nil {
			storageErr(w, e)
			return
		}
		reply(w, status, data)
	}
	switch route {
	case "GET /api/world":
		reply(w, 200, world(now, s.unit))
	case "POST /api/expeditions":
		if p.Active != nil || p.Recovery != nil || p.Health < 35 {
			fail(w, 409, "Сталкер занят или нуждается в лечении")
			return
		}
		q, v, e := readPlan(r, p, now)
		if e != nil {
			fail(w, e.status, e.msg)
			return
		}
		p.Active = &Trip{Plan: q, Readiness: v, Started: now, Ends: now.Add(time.Duration(durations[q.Duration]) * s.unit)}
		persist(201, p.Active)
	case "POST /api/preview":
		_, v, e := readPlan(r, p, now)
		if e != nil {
			fail(w, e.status, e.msg)
			return
		}
		reply(w, 200, v)
	case "POST /api/base/buy", "POST /api/base/sell", "POST /api/base/repair", "POST /api/base/rest", "POST /api/base/heal":
		if e := baseAction(r, &p, now, s.unit); e != nil {
			fail(w, e.status, e.msg)
			return
		}
		persist(200, p)
	case "GET /api/base":
		reply(w, 200, p)
	default:
		fail(w, 404, "Нет такого маршрута")
	}
}
