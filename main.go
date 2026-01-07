package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/fadlinrizqif/rssgator/internal/command"
	"github.com/fadlinrizqif/rssgator/internal/config"
	"github.com/fadlinrizqif/rssgator/internal/database"
	"github.com/fadlinrizqif/rssgator/internal/middleware"

	_ "github.com/lib/pq"
)

func main() {
	argumentName := os.Args[1:]
	fmt.Println(argumentName)

	if len(argumentName) < 1 {
		log.Fatal("Not enough argument")
		return
	}

	data, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}

	db, err := sql.Open("postgres", data.DbURL)
	dbQueries := database.New(db)

	st := command.State{
		Db:          dbQueries,
		ConfigState: &data,
	}

	commandSet := command.Command{
		Name:      argumentName[0],
		Arguments: argumentName,
	}

	handleAddfeed := middleware.MiddlewareLoggedIn(command.CreateFeed)
	handleFollowLoggedIn := middleware.MiddlewareLoggedIn(command.HandleFollow)
	handleGetFollowsLoggedIn := middleware.MiddlewareLoggedIn(command.HandleGetFeedFollows)
	handleUnfollowFeedLoggedIn := middleware.MiddlewareLoggedIn(command.HandleUnfollowFeed)

	commandHandle := command.Commands{
		CommandName: map[string]func(*command.State, command.Command) error{
			"login":     command.HandleLogin,
			"register":  command.HandleRegister,
			"delete":    command.HandleDelete,
			"users":     command.HandleGetUsers,
			"agg":       command.HandleGetrss,
			"addfeed":   handleAddfeed,
			"feeds":     command.GetFeeds,
			"follow":    handleFollowLoggedIn,
			"following": handleGetFollowsLoggedIn,
			"unfollow":  handleUnfollowFeedLoggedIn,
		},
	}
	commandHandle.Register(commandSet.Name, commandHandle.CommandName[commandSet.Name])

	commandHandle.Run(&st, commandSet)

}
