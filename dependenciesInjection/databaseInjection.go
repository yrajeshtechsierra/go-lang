package main

import "fmt"

type UserRespository interface {
	Save(user string)
}

type MySQLRepo struct{}

func (MySQLRepo) Save(user string) {
	fmt.Println("Saving: ", user, "in MYSQL DB")
}

type MongoRepo struct{}

func (MongoRepo) Save(user string) {
	fmt.Println("Saving: ", user, "in MongoDB")
}

type UserServices struct {
	repo UserRespository
}

func NewUserService(r UserRespository) *UserServices {
	return &UserServices{repo: r}
}

func (u *UserServices) Register(user string) {
	u.repo.Save(user)
	fmt.Println("User registered successfully...!")
}
