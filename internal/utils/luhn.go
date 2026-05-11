package utils

import (
	"math/rand"
	"strconv"
	"time"
)

func GenerateCardNumber() string {

	rand.Seed(time.Now().UnixNano())

	number := "400000"

	for len(number) < 15 {
		number += strconv.Itoa(rand.Intn(10))
	}

	sum := 0
	alternate := true

	for i := len(number) - 1; i >= 0; i-- {

		n, _ := strconv.Atoi(string(number[i]))

		if alternate {
			n *= 2

			if n > 9 {
				n -= 9
			}
		}

		sum += n
		alternate = !alternate
	}

	check := (10 - (sum % 10)) % 10

	return number + strconv.Itoa(check)
}