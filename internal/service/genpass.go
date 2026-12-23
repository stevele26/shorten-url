package service

import (
	"crypto/rand"
	"math/big"
)

type GenPass interface {
	GeneratePassword(length int) (string, error)
}

type genPass struct {
}

func NewGenPass() GenPass {
	return &genPass{}
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func (g *genPass) GeneratePassword(length int) (string, error) {
	// Create a pw array and pass the length
	password := make([]byte, length)

	// Run for loop to random pick character in the charset
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		// assign randomed character into pw
		password[i] = charset[n.Int64()]
	}

	// Return pw
	return string(password), nil
}