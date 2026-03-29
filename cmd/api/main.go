package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	_ "github.com/lib/pq"
)

var (
	port = flag.String("port", "8080", "API Gateway port")
	dbURL = flag.String("db-url", "", "PostgreSQL database URL")
)

func main() {
	flag.Parse()

	// Initialize database
	db, err := initDB(*dbURL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize router
	router := mux.NewRouter()

	// Register API routes
	registerRoutes(router, db)

	// Initialize server
	srv := &http.Server{
		Addr:    ":" + *port,
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Printf("API Gateway starting on port %s", *port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func registerRoutes(router *mux.Router, db *sql.DB) {
	// Health check
	router.HandleFunc("/health", healthCheck).Methods("GET")

	// API v1
	api := router.PathPrefix("/api/v1").Subrouter()

	// Markets
	api.HandleFunc("/markets", getMarkets(db)).Methods("GET")
	api.HandleFunc("/markets/{id}", getMarket(db)).Methods("GET")

	// Orders
	api.HandleFunc("/orders", createOrder(db)).Methods("POST")
	api.HandleFunc("/orders/{id}", getOrder(db)).Methods("GET")
	api.HandleFunc("/orders", listOrders(db)).Methods("GET")

	// Metrics
	router.Handle("/metrics", promhttp.Handler()).Methods("GET")
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
}

func initDB(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Create tables
	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS markets (
		id VARCHAR(255) PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT,
		close_price DECIMAL(18, 8),
		open_price DECIMAL(18, 8),
		high_price DECIMAL(18, 8),
		low_price DECIMAL(18, 8),
		volume DECIMAL(18, 8),
		timestamp TIMESTAMP NOT NULL
	);

	CREATE TABLE IF NOT EXISTS orders (
		id VARCHAR(255) PRIMARY KEY,
		market_id VARCHAR(255) NOT NULL,
		side VARCHAR(10) NOT NULL,
		size DECIMAL(18, 8) NOT NULL,
		price DECIMAL(18, 8) NOT NULL,
		status VARCHAR(50) NOT NULL,
		tx_hash VARCHAR(255),
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL,
		FOREIGN KEY (market_id) REFERENCES markets(id)
	);

	CREATE TABLE IF NOT EXISTS trades (
		id VARCHAR(255) PRIMARY KEY,
		order_id VARCHAR(255) NOT NULL,
		side VARCHAR(10) NOT NULL,
		size DECIMAL(18, 8) NOT NULL,
		price DECIMAL(18, 8) NOT NULL,
		fee DECIMAL(18, 8),
		created_at TIMESTAMP NOT NULL,
		FOREIGN KEY (order_id) REFERENCES orders(id)
	);
	`

	_, err := db.Exec(query)
	return err
}

// Market handlers
func getMarkets(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT * FROM markets ORDER BY timestamp DESC LIMIT 100")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var markets []map[string]interface{}
		for rows.Next() {
			var id, title, description string
			var closePrice, openPrice, highPrice, lowPrice, volume float64
			var timestamp time.Time

			if err := rows.Scan(&id, &title, &description, &closePrice, &openPrice, &highPrice, &lowPrice, &volume, &timestamp); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			markets = append(markets, map[string]interface{}{
				"id":          id,
				"title":       title,
				"description": description,
				"close_price": closePrice,
				"open_price":  openPrice,
				"high_price":  highPrice,
				"low_price":   lowPrice,
				"volume":      volume,
				"timestamp":   timestamp,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(markets)
	}
}

func getMarket(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		var title, description string
		var closePrice, openPrice, highPrice, lowPrice, volume float64
		var timestamp time.Time

		err := db.QueryRow("SELECT * FROM markets WHERE id = $1", id).
			Scan(&title, &description, &closePrice, &openPrice, &highPrice, &lowPrice, &volume, &timestamp)

		if err != nil {
			http.Error(w, "Market not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":          id,
			"title":       title,
			"description": description,
			"close_price": closePrice,
			"open_price":  openPrice,
			"high_price":  highPrice,
			"low_price":   lowPrice,
			"volume":      volume,
			"timestamp":   timestamp,
		})
	}
}

// Order handlers
func createOrder(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MarketID string  `json:"market_id"`
			Side     string  `json:"side"`
			Size     float64 `json:"size"`
			Price    float64 `json:"price"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		orderID := uuid.New().String()
		now := time.Now()

		_, err := db.Exec(`
			INSERT INTO orders (id, market_id, side, size, price, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, orderID, req.MarketID, req.Side, req.Size, req.Price, "pending", now, now)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": orderID,
			"status": "pending",
		})
	}
}

func getOrder(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		var marketID, side string
		var size, price float64
		var status, txHash string
		var createdAt, updatedAt time.Time

		err := db.QueryRow("SELECT * FROM orders WHERE id = $1", id).
			Scan(&marketID, &side, &size, &price, &status, &txHash, &createdAt, &updatedAt)

		if err != nil {
			http.Error(w, "Order not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":            id,
			"market_id":     marketID,
			"side":          side,
			"size":          size,
			"price":         price,
			"status":        status,
			"tx_hash":       txHash,
			"created_at":    createdAt,
			"updated_at":    updatedAt,
		})
	}
}

func listOrders(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT * FROM orders ORDER BY created_at DESC LIMIT 100")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var orders []map[string]interface{}
		for rows.Next() {
			var id, marketID, side, status, txHash string
			var size, price float64
			var createdAt, updatedAt time.Time

			if err := rows.Scan(&id, &marketID, &side, &size, &price, &status, &txHash, &createdAt, &updatedAt); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			orders = append(orders, map[string]interface{}{
				"id":          id,
				"market_id":   marketID,
				"side":        side,
				"size":        size,
				"price":       price,
				"status":      status,
				"tx_hash":     txHash,
				"created_at":  createdAt,
				"updated_at":  updatedAt,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orders)
	}
}
