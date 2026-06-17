package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func SendEmail(email string) error {

	if rand.Float32() > 0.7 {
		return errors.New("failed to send email")
	}

	time.Sleep(3 * time.Second)

	fmt.Printf("Email sent to %s\n", email)

	return nil
}
