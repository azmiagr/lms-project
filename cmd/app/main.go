package main

import (
	"log"
	"stuudi/internal/handler/rest"
	"stuudi/internal/repository"
	"stuudi/internal/service"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/config"
	"stuudi/pkg/database/mariadb"
	"stuudi/pkg/jwt"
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
	svc := service.NewService(repo, bcrypt, jwt)
	rest := rest.NewRest(svc)

	rest.MountEndpoint()
	rest.Run()

}
