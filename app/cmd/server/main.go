package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AjoloteCosmico/crud_intervenciones/app/frontend"
	"github.com/AjoloteCosmico/crud_intervenciones/app/internal/auth"
	"github.com/AjoloteCosmico/crud_intervenciones/app/internal/handlers"
	"github.com/AjoloteCosmico/crud_intervenciones/app/migrations"
)

func main() {
	addr := env("APP_ADDR", ":8080")
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL no está configurada")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("configurar conexión PostgreSQL: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := db.PingContext(ctx); err != nil {
		cancel()
		log.Fatalf("conectar con PostgreSQL: %v", err)
	}
	cancel()
	log.Print("conexión PostgreSQL establecida")

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			if err := runMigrations(db); err != nil {
				log.Fatalf("ejecutar migraciones: %v", err)
			}
			log.Print("migraciones aplicadas correctamente")
			return
		case "create-admin":
			if err := auth.CreateInitialAdmin(db); err != nil {
				log.Fatalf("crear administrador: %v", err)
			}
			return
		default:
			log.Fatalf("comando desconocido: %s", os.Args[1])
		}
	}

	secureCookies := auth.ParseBool(os.Getenv("APP_COOKIE_SECURE"), strings.EqualFold(env("APP_ENV", "production"), "production"))
	authService := auth.New(db, secureCookies)

	apiMux := http.NewServeMux()
	authService.RegisterPublic(apiMux)

	// Business endpoints are registered separately and protected as a group.
	// Public auth endpoints above remain directly reachable.
	businessMux := http.NewServeMux()
	handlers.Register(businessMux, db)
	handlers.RegisterCatalogs(businessMux, db)
	handlers.RegisterObjectWrites(businessMux, db)
	handlers.RegisterObjectImages(businessMux, db)
	handlers.RegisterMovements(businessMux, db)
	handlers.RegisterUsers(businessMux, db)
	apiMux.Handle("/api/v1/", authService.RequireSession(businessMux))

	mux := http.NewServeMux()
	mux.Handle("/api/v1/", apiMux)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.Handle("/", http.FileServer(http.FS(frontend.Files)))

	server := &http.Server{
		Addr:              addr,
		Handler:           auth.SecurityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("servidor escuchando en %s", addr)
	log.Fatal(server.ListenAndServe())
}

func runMigrations(db *sql.DB) error {
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db, ".")
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
