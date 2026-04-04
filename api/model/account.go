package model

type Profile struct {
	Name        Name   `json:"name" validate:"required"`
	DateOfBirth string `json:"date_of_birth" validate:"required,datetime=2006-01-02"`
	Avatar      string `json:"avatar" validate:"omitempty,url"`
}

type Name struct {
	First   string `json:"first" validate:"required,min=1,max=255"`
	Last    string `json:"last" validate:"required,min=1,max=255"`
	Display string `json:"display" validate:"required,min=1,max=255"`
}

//

type ActionAccountCreate struct {
	Email    string  `json:"email" validate:"required,email"`
	Password string  `json:"password" validate:"required,min=8,max=256"`
	Profile  Profile `json:"profile" validate:"required"`
}
