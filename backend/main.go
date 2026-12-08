package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

type order struct {
	ID        int64     `json:"id"`
	Item      string    `json:"item"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
}

type server struct {
	db       *sql.DB
	servedBy string
}

func main() {
	db, err := openDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := &server{
		db:       db,
		servedBy: os.Getenv("SERVED_BY"),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", app.health)
	mux.HandleFunc("GET /info", app.info)
	mux.HandleFunc("GET /orders", app.listOrders)
	mux.HandleFunc("POST /orders", app.createOrder)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stopped
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("server shutdown: %v", err)
		}
	}()

	log.Printf("listening on %s", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func openDatabase() (*sql.DB, error) {
	required := []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_NAME"}
	for _, name := range required {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return nil, fmt.Errorf("%s must be set", name)
		}
	}

	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("DB_PORT must be a valid TCP port")
	}

	connectionURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
		Host:   fmt.Sprintf("%s:%d", os.Getenv("DB_HOST"), port),
		Path:   "/" + os.Getenv("DB_NAME"),
	}
	query := connectionURL.Query()
	query.Set("sslmode", "disable")
	connectionURL.RawQuery = query.Encode()

	db, err := sql.Open("postgres", connectionURL.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for {
		if err := db.PingContext(ctx); err == nil {
			break
		}
		if ctx.Err() != nil {
			db.Close()
			return nil, fmt.Errorf("connect to database: %w", ctx.Err())
		}
		time.Sleep(time.Second)
	}

	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			item TEXT NOT NULL,
			quantity INTEGER NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create orders table: %w", err)
	}

	return db, nil
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func (s *server) info(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"served_by": s.servedBy})
}

func (s *server) listOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id, item, quantity, created_at
		FROM orders
		ORDER BY id
	`)
	if err != nil {
		http.Error(w, "could not load orders", http.StatusInternalServerError)
		log.Printf("query orders: %v", err)
		return
	}
	defer rows.Close()

	orders := make([]order, 0)
	for rows.Next() {
		var current order
		if err := rows.Scan(&current.ID, &current.Item, &current.Quantity, &current.CreatedAt); err != nil {
			http.Error(w, "could not load orders", http.StatusInternalServerError)
			log.Printf("scan order: %v", err)
			return
		}
		orders = append(orders, current)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "could not load orders", http.StatusInternalServerError)
		log.Printf("iterate orders: %v", err)
		return
	}

	writeJSON(w, http.StatusOK, orders)
}

func (s *server) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request struct {
		Item     string `json:"item"`
		Quantity int    `json:"quantity"`
	}
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid order JSON", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		} else {
			http.Error(w, "invalid order JSON", http.StatusBadRequest)
		}
		return
	}

	request.Item = strings.TrimSpace(request.Item)
	if request.Item == "" || request.Quantity < 1 {
		http.Error(w, "item is required and quantity must be at least 1", http.StatusBadRequest)
		return
	}

	var created order
	err := s.db.QueryRowContext(r.Context(), `
		INSERT INTO orders (item, quantity)
		VALUES ($1, $2)
		RETURNING id, item, quantity, created_at
	`, request.Item, request.Quantity).Scan(
		&created.ID,
		&created.Item,
		&created.Quantity,
		&created.CreatedAt,
	)
	if err != nil {
		http.Error(w, "could not create order", http.StatusInternalServerError)
		log.Printf("insert order: %v", err)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
