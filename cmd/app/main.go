package main

import (
	"log"
	"stuudi/internal/handler/rest"
	"stuudi/internal/jobs"
	"stuudi/internal/repository"
	"stuudi/internal/service"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/config"
	"stuudi/pkg/database/mariadb"
	"stuudi/pkg/jwt"
	"stuudi/pkg/middleware"
	"stuudi/pkg/supabase"
)

func main() {
	config.LoadEnvironment()

	db, err := mariadb.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	err = mariadb.Migrate(db)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewRepository(db)
	bcrypt := bcrypt.Init()
	jwt := jwt.Init()
	supabase := supabase.Init()
	svc := service.NewService(repo, bcrypt, jwt, supabase)
	middleware := middleware.Init(svc, jwt, repo)
	rest := rest.NewRest(svc, middleware)

	rest.MountEndpoint()
	go jobs.CleanupExpiredSessions(repo)
	rest.Run()

}
