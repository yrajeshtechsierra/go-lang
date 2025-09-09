package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type User struct {
	ID   int
	Name string
}

type UserRepo interface {
	Create(user User)
	Read() []User
	Update(id int, newName string) bool
	Delete(id int) bool
}

type InMemoryUserRespo struct {
	users []User
}

func NewInMemoryUserRepo() *InMemoryUserRespo {
	return &InMemoryUserRespo{users: []User{}}
}

func (r *InMemoryUserRespo) Create(user User) {
	r.users = append(r.users, user)
}

func (r *InMemoryUserRespo) Read() []User {
	return r.users
}

func (r *InMemoryUserRespo) Update(id int, newName string) bool {
	for i := range r.users {
		if r.users[i].ID == id {
			r.users[i].Name = newName
			return true
		}
	}
	return false
}

func (r *InMemoryUserRespo) Delete(id int) bool {

	for i := range r.users {
		if r.users[i].ID == id {
			r.users = append(r.users[:i], r.users[i+1:]...)
			return true
		}
	}

	return false
}

type UserService struct {
	repo UserRepo
}

func NewUserService(r UserRepo) *UserService {
	return &UserService{repo: r}
}

func main() {
	repo := NewInMemoryUserRepo()
	service := NewUserService(repo)
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nChoose operation: 1.Create 2.Read 3.Update 4.Delete 5.Exit")
		fmt.Println("Enter a number: ")
		choiceStr, _ := reader.ReadString('\n')
		choiceStr = strings.TrimSpace(choiceStr)
		choice, _ := strconv.Atoi(choiceStr)

		switch choice {
		case 1:
			fmt.Print("Enter ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))

			fmt.Print("Enter Name: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			service.repo.Create(User{ID: id, Name: name})
			fmt.Println("User added successfully!")
		case 2:
			users := service.repo.Read()
			fmt.Println("Users:", users)
		case 3:
			fmt.Print("Enter ID to update: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))

			fmt.Print("Enter New Name: ")
			newName, _ := reader.ReadString('\n')
			newName = strings.TrimSpace(newName)

			if service.repo.Update(id, newName) {
				fmt.Println("User updated successfully!")
			} else {
				fmt.Println("User not found!")
			}

		case 4:
			fmt.Print("Enter ID to delete: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))

			if service.repo.Delete(id) {
				fmt.Println("User deleted successfully!")
			} else {
				fmt.Println("User not found!")
			}

		case 5:
			fmt.Println("Exiting program...")
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
