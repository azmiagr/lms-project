package main

import (
	"github.com/azmiagr/lms-project/internal/handler/rest"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/internal/service"
	"github.com/azmiagr/lms-project/pkg/bcrypt"
	"github.com/azmiagr/lms-project/pkg/config"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	"github.com/azmiagr/lms-project/pkg/jobs"
	"github.com/azmiagr/lms-project/pkg/jwt"
	"github.com/azmiagr/lms-project/pkg/middleware"
	"github.com/azmiagr/lms-project/pkg/scheduler"
	"github.com/azmiagr/lms-project/pkg/supabase"
	"log"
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
