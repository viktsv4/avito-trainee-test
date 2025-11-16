package main

import (
	"database/sql"
	"log"
	"net/http"
	"pr_service/internal/handler"
	"pr_service/internal/repository/pr"
	"pr_service/internal/repository/team"
	"pr_service/internal/repository/user"
	"pr_service/internal/service"
	"pr_service/migrations"
	_ "github.com/lib/pq"
)

func main() {

	db, err := sql.Open("postgres", "postgres://postgres:password@localhost:5435/pr_service?sslmode=disable")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Database connection failed:", err)
	}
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
	userHandler := handlers.NewUserHandler(userService,prService)
	prHandler := handlers.NewPRHandler(prService)


	router := handlers.NewRouter(teamHandler, userHandler, prHandler)

	port := ":8080"
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(port, router))
}
