package main

import (
	"log"
	"os"

	"database/sql"
	"github.com/kadenosborn2019-cmyk/gator/internal/config"
	"github.com/kadenosborn2019-cmyk/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
}

func main() {
	data, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	mainState := &state{
		cfg: &data,
	}

	cmds := commands{
		registerdCommands: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
		os.Exit(1)
	}
	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	err = cmds.run(mainState, command{name: cmdName, args: cmdArgs})
	if err != nil {
		log.Fatal(err)
	}
}
