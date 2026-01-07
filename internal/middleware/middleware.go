package middleware

import (
	"context"

	"github.com/fadlinrizqif/rssgator/internal/command"
	"github.com/fadlinrizqif/rssgator/internal/database"
)

func MiddlewareLoggedIn(handler func(s *command.State, cmd command.Command, user database.User) error) func(*command.State, command.Command) error {

	return func(s *command.State, cmd command.Command) error {
		ctx := context.Background()
		user, err := s.Db.GetUser(ctx, s.ConfigState.CurrentUsername)
		if err != nil {
			return err
		}
		handler(s, cmd, user)
		return nil
	}

}
