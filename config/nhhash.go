package config

import (
	"errors"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}

// create and load hash
var PasswordHashString = ""

func LoadHashWithDefault(filename string, password string) string {
	// check if hash file exists

	if !exists(filename) {
		log.Println("err ")
		PasswordHashString, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal("LoadHashWithDefault ERROR ", err)

		}
		if err := os.WriteFile(filename, PasswordHashString, 0644); err != nil {
			log.Fatal("LoadHashWithDefault ERROR " + err.Error())
		}
		return string(PasswordHashString)
	}
	PasswordHashString, errf := os.ReadFile(filename)
	if errf != nil {
		log.Fatal("LoadHashWithDefault ERROR")
	}

	return string(PasswordHashString)
}

// hash and salt
func HashAndSalt(pwd []byte) string {
	hash, err := bcrypt.GenerateFromPassword(pwd, bcrypt.MinCost)
	if err != nil {
		log.Println(err)
	}
	// GenerateFromPassword returns a byte slice so we need to
	// convert the bytes to a string and return it
	return string(hash)
}

// validate password
func ComparePasswords(hashedPwd string, plainPwd []byte) bool {
	byteHash := []byte(hashedPwd)
	err := bcrypt.CompareHashAndPassword(byteHash, plainPwd)
	if err != nil {
		log.Println(err)
		return false
	}

	return true
}
