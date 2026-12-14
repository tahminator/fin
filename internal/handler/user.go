package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type User struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email" format:"email"`
	Name          *string   `json:"name"`
	IsAdmin       bool      `json:"isAdmin"`
	TermsAccepted bool      `json:"termsAccepted" doc:"Whether the user has accepted the current terms; every other endpoint answers 403 until they do"`
}

func newUser(user domain.User) User {
	return User{
		ID:            user.ID,
		Email:         user.Email,
		Name:          user.Name,
		IsAdmin:       user.IsAdmin,
		TermsAccepted: user.AcceptedTerms(),
	}
}

type AllowedUser struct {
	ID                uuid.UUID `json:"id"`
	Email             string    `json:"email" format:"email"`
	Name              *string   `json:"name" doc:"Google profile name, null until the user signs in"`
	IsAdmin           bool      `json:"isAdmin"`
	SignedIn          bool      `json:"signedIn" doc:"Whether the user has signed in with Google; the email can only change before then"`
	PlaidConfigured   bool      `json:"plaidConfigured"`
	AlpacaConfigured  bool      `json:"alpacaConfigured"`
	TermsAccepted     bool      `json:"termsAccepted"`
	ConnectionsLinked int       `json:"connectionsLinked" doc:"Connections this user has ever made, including removed ones; Plaid's Trial plan counts the same way"`
	CreatedAt         time.Time `json:"createdAt"`
}

func newAllowedUser(user domain.UserOverview) AllowedUser {
	return AllowedUser{
		ID:                user.ID,
		Email:             user.Email,
		Name:              user.Name,
		IsAdmin:           user.IsAdmin,
		SignedIn:          user.GoogleSub != nil,
		PlaidConfigured:   user.PlaidConfigured,
		AlpacaConfigured:  user.AlpacaConfigured,
		TermsAccepted:     user.AcceptedTerms(),
		ConnectionsLinked: user.ConnectionsLinked,
		CreatedAt:         user.CreatedAt,
	}
}

type AllowedUserBody struct {
	Email   string `json:"email" format:"email" maxLength:"320"`
	IsAdmin bool   `json:"isAdmin"`
}

type ListAllowedUsersInput struct {
	PageParams
}

type CreateAllowedUserInput struct {
	Body AllowedUserBody
}

type AllowedUserPathInput struct {
	UserID string `path:"userId" format:"uuid"`
}

type UpdateAllowedUserBody struct {
	AllowedUserBody

	ConnectionsLinked *int `json:"connectionsLinked,omitempty" minimum:"0" maximum:"10000" doc:"Overrides the user's lifetime connection count; omit to leave it unchanged"`
}

type UpdateAllowedUserInput struct {
	AllowedUserPathInput
	Body UpdateAllowedUserBody
}

type AllowedUserOutput struct {
	Body AllowedUser
}
