package errdefs

import "errors"

var (
	ErrWrongCredentials     = errors.New("Wrong username or password")             // Wrong username or password
	ErrWrongCode            = errors.New("Wrong code")                             // Wrong code
	ErrUserAlreadyExists    = errors.New("User with that username already exists") // User with that username already exists
	ErrWrongUsername        = errors.New("Wrong username")                         // Wrong username
	ErrRequestAlreadyExists = errors.New("Friend request already exists")          // Friend request already exists
	ErrRequestNotFound      = errors.New("Friend request not found")               // Friend request not found
	ErrNotFriends           = errors.New("Users are not friends")                  // Users are not friends
	ErrUsernameIsNotString  = errors.New("Username is not string")                 // Username is not string
	ErrAlreadyFriends       = errors.New("Users already friends")                  // Users already friends
	ErrUserNotFound         = errors.New("User not found")                         // User not found
	ErrWrongChatID          = errors.New("Wrong chat ID")
)
