package handler

import "fmt"

func HandlerLogin(s *State, cmd Command) error{
	if len(cmd.Arguments) < 1{
		return fmt.Errorf("login command expects a single argument")
	}

	username := cmd.Arguments[0]
	s.Config.SetUser(username)
	fmt.Println(username + " has been set!")
	return nil
}