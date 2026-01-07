package command

import (
	"context"
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/fadlinrizqif/rssgator/internal/config"
	"github.com/fadlinrizqif/rssgator/internal/database"
	"github.com/fadlinrizqif/rssgator/internal/rss"
	"github.com/google/uuid"
)

type State struct {
	Db          *database.Queries
	ConfigState *config.Config
}

type Command struct {
	Name      string
	Arguments []string
}

type Commands struct {
	CommandName map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {

	if err := c.CommandName[cmd.Name](s, cmd); err != nil {
		return err
	}
	return nil
}

func (c *Commands) Register(name string, f func(*State, Command) error) error {
	c.CommandName[name] = f

	return nil
}

func HandleLogin(s *State, cmd Command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("empty arguments")
	}
	ctx := context.Background()
	_, err := s.Db.GetUser(ctx, cmd.Arguments[1])
	if err != nil {
		fmt.Print("user not found")
		return nil
	}

	s.ConfigState.Setuser(cmd.Arguments[1])
	fmt.Println("Login Successful")
	return nil
}

func HandleRegister(s *State, cmd Command) error {
	if len(cmd.Arguments) < 2 {
		fmt.Print("Missing arguments")
		return nil
	}

	ctx := context.Background()

	checUser, _ := s.Db.GetUser(ctx, cmd.Arguments[1])
	if checUser.Name == cmd.Arguments[1] {
		fmt.Print("user already exist")
		return nil
	}

	newUUID := uuid.New()
	newArgs := database.CreateUserParams{
		ID: uuid.NullUUID{
			UUID:  newUUID,
			Valid: true,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[1],
	}

	_, err := s.Db.CreateUser(ctx, newArgs)
	if err != nil {
		return err
	}

	s.ConfigState.Setuser(cmd.Arguments[1])
	fmt.Println("Users successfully created")
	fmt.Print(newArgs)

	return nil

}

func HandleDelete(s *State, cmd Command) error {
	ctx := context.Background()
	if err := s.Db.DeleteUsers(ctx); err != nil {
		return err
	}

	fmt.Print("The content of the user's table has been deleted")
	return nil
}

func HandleGetUsers(s *State, cmd Command) error {
	ctx := context.Background()
	users, err := s.Db.GetUsers(ctx)
	if err != nil {
		return err
	}

	for i, user := range users {
		noUser := i + 1
		if user.Name == s.ConfigState.CurrentUsername {
			fmt.Printf("%v. %s (current)\n", noUser, user.Name)
			continue
		}
		fmt.Printf("%v. %s\n", noUser, user.Name)
	}

	return nil

}

func HandleGetrss(s *State, cmd Command) error {
	ctx := context.Background()
	newRss, err := rss.FechFeed(ctx, "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	for i, rssData := range newRss.Channel.Item {
		fmt.Printf("%v. %s\n", i+1, rssData.Title)
		fmt.Print("\n")
		fmt.Println(html.UnescapeString(rssData.Description))
		fmt.Print("\n")
		fmt.Println("==========================================")
		fmt.Print("\n")
	}

	return nil
}

func CreateFeed(s *State, cmd Command, user database.User) error {
	ctx := context.Background()

	//getUser, err := s.Db.GetUser(ctx, s.ConfigState.CurrentUsername)
	//if err != nil {
	//	return err
	//}

	newUUID := uuid.New()
	newFeed := database.CreateFeedParams{
		ID: uuid.NullUUID{
			UUID:  newUUID,
			Valid: true,
		},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Name:       cmd.Arguments[1],
		Url:        cmd.Arguments[2],
		AuthorName: s.ConfigState.CurrentUsername,
	}

	newFollow := database.CreateFeedFollowParams{
		ID:        newUUID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID.UUID,
		FeedID:    newUUID,
	}

	s.Db.CreateFeed(ctx, newFeed)
	dataFollow, err := s.Db.CreateFeedFollow(ctx, newFollow)
	if err != nil {
		return err
	}

	fmt.Println("The feed has been successfully created")
	fmt.Printf("name: %s\n", dataFollow.UserName)
	fmt.Printf("following feed: %s\n", dataFollow.FeedName)

	return nil

}

func GetFeeds(s *State, cmd Command) error {
	ctx := context.Background()
	dataFeeds, err := s.Db.GetAllFeeds(ctx)
	if err != nil {
		return err
	}

	for i, dataFeed := range dataFeeds {
		fmt.Printf("%d. %s \n", i+1, dataFeed.Name)
		fmt.Printf("   %s \n", dataFeed.Url)
		fmt.Printf("   Author Name: %s \n", dataFeed.AuthorName)

	}

	return nil

}

func HandleFollow(s *State, cmd Command, user database.User) error {
	ctx := context.Background()
	//getUser, err := s.Db.GetUser(ctx, s.ConfigState.CurrentUsername)
	//if err != nil {
	//	return err
	//}
	getUrl, err := s.Db.GetFeed(ctx, cmd.Arguments[1])
	if err != nil {
		fmt.Print("url not found")
		return err
	}
	newUUID := uuid.New()
	newArgs := database.CreateFeedFollowParams{
		ID:        newUUID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID.UUID,
		FeedID:    getUrl.ID.UUID,
	}

	newFollow, err := s.Db.CreateFeedFollow(ctx, newArgs)
	if err != nil {
		return err
	}

	fmt.Printf("name: %s\n", newFollow.UserName)
	fmt.Printf("following feed: %s\n", newFollow.FeedName)
	return nil
}

func HandleGetFeedFollows(s *State, cmd Command, user database.User) error {
	ctx := context.Background()

	//getUser, err := s.Db.GetUser(ctx, s.ConfigState.CurrentUsername)
	//if err != nil {
	//	return err
	//}

	listFeed, err := s.Db.GetFeedFollowsForUser(ctx, user.Name)
	if err != nil {
		fmt.Print("users not found")
		return nil
	}

	fmt.Printf("List of %s's following:\n", user.Name)
	for i, feeds := range listFeed {
		fmt.Printf("%v. %s\n", i+1, feeds.FeedName)
	}

	return nil
}

func HandleUnfollowFeed(s *State, cmd Command, user database.User) error {
	ctx := context.Background()
	getUrl, err := s.Db.GetFeed(ctx, cmd.Arguments[1])
	if err != nil {
		fmt.Print("url not found")
		return err
	}

	unfollowParams := database.UnfollowFeedsParams{
		UserID: user.ID.UUID,
		FeedID: getUrl.ID.UUID,
	}

	s.Db.UnfollowFeeds(ctx, unfollowParams)
	fmt.Printf("Unfollow '%s'", getUrl.Name)
	return nil
}
