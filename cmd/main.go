package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"
	"pr_service/internal/handler"
	"pr_service/internal/repository/pr"
	"pr_service/internal/repository/team"
	"pr_service/internal/repository/user"
	"pr_service/internal/service"
	"pr_service/migrations"

	_ "github.com/lib/pq"
)

func main() {
	postgresURL := os.Getenv("POSTGRES_URL")
	serverPORT := os.Getenv("SERVER_API")

	var db *sql.DB
	var err error
	
	for i := range 5 {
		db, err = sql.Open("postgres", postgresURL)
		if err != nil {
			log.Printf("Failed to connect to database (attempt %d): %v", i+1, err)
			time.Sleep(2 * time.Second)
			continue
		}

		err = db.Ping()
		if err != nil {
			log.Printf("Database ping failed (attempt %d): %v", i+1, err)
			db.Close()
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}

	if err != nil {
		log.Fatal("Failed to connect to database after retries:", err)
	}
	defer db.Close()

	if err := migrations.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	log.Println("Database connected and migrations applied successfully!")
	
	teamRepo := team.NewPostgresTeamRepository(db)
	userRepo := user.NewPostgresUserRepository(db)
	prRepo := pr.NewPostgresPRRepository(db)

	teamService := service.NewTeamService(teamRepo)
	userService := service.NewUserService(userRepo)
	prService := service.NewPRService(prRepo, teamRepo, userRepo)

	teamHandler := handlers.NewTeamHandler(teamService)
	userHandler := handlers.NewUserHandler(userService, prService)
	prHandler := handlers.NewPRHandler(prService)

	router := handlers.NewRouter(teamHandler, userHandler, prHandler)

	port := ":" + serverPORT
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(port, router))
}