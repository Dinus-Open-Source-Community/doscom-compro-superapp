package main

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a command: 'up' or 'down'")
	}

	dirrection := os.Args[1]

	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
	dbURL, exist := os.LookupEnv("DBURL")
	if !exist {
		panic(fmt.Sprintf("please you need to set the environment, %s is not set", "DBURL"))
	}

	m, err := migrate.New("file://./migrations", dbURL)

	if err != nil {
		log.Fatal(err)
	}

	switch dirrection {

	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}

	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}

	default:
		log.Fatal("Unknown command: use 'up' or 'down'")
	}

}
