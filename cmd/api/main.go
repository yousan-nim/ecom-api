package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"ecom-api/internal/config"
	svc "ecom-api/service"
	th "ecom-api/transport/http"
	"ecom-api/util"

	"ecom-api/db"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Initialize JWT
	jwt := &util.JWT{
		Secret: []byte(cfg.JWTSecret),
		Issuer: cfg.JWTIssuer,
		TTL:    time.Duration(cfg.JWTTTLMin) * time.Minute,
	}

	// Connect to database
	dbCfg := db.Config{
		Host:    getEnvOrDefault("DB_HOST", "localhost"),
		Port:    getEnvOrDefault("DB_PORT", "5432"),
		User:    getEnvOrDefault("DB_USER", "postgres"),
		Pass:    getEnvOrDefault("DB_PASSWORD", "password"),
		Name:    getEnvOrDefault("DB_NAME", "ecom"),
		SSLMode: getEnvOrDefault("DB_SSLMODE", "disable"),
	}

	client, err := db.Connect(dbCfg)
	if err != nil {
		log.Fatal("database connect:", err)
	}
	defer client.DB.Close()

	authSvc := &svc.AuthService{DB: client, JWT: jwt}
	productSvc := &svc.ProductService{DB: client}
	cartSvc := &svc.CartService{DB: client}
	orderSvc := &svc.OrderService{DB: client}

	authH := &th.AuthHandler{Svc: authSvc}
	productH := &th.ProductHandler{Svc: productSvc}
	cartH := &th.CartHandler{Svc: cartSvc}
	orderH := &th.OrderHandler{Svc: orderSvc}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	r.Route("/v1", func(r chi.Router) {
		// Auth
		r.Post("/auth/signup", authH.Signup)
		r.Post("/auth/signin", authH.Signin)

		// Products (public)
		r.Mount("/products", productH.Routes())

		// Secured
		r.Group(func(pr chi.Router) {
			pr.Use(th.Auth(jwt))
			pr.Get("/auth/me", authH.Me)
			pr.Post("/cart/items", cartH.AddItem)
			pr.Post("/orders", orderH.Place)
		})
	})

	addr := ":" + cfg.AppPort
	if cfg.AppPort == "" {
		addr = ":8080"
	}
	fmt.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
