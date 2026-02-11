package main

import (
	"log"
	"stuudi/internal/handler/rest"
	"stuudi/internal/repository"
	"stuudi/internal/service"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/config"
	"stuudi/pkg/database/mariadb"
	"stuudi/pkg/jobs"
	"stuudi/pkg/jwt"
	"stuudi/pkg/middleware"
	"stuudi/pkg/scheduler"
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

	examScheduler := scheduler.NewExamReminderScheduler(db, svc.Notification, repo.Exam)
	examScheduler.Start()
	defer examScheduler.Stop()

	rest.MountEndpoint()
	go jobs.CleanupExpiredSessions(repo)
	rest.Run()

}
