package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
)

const (
	lowercase = "abcdefghijklmnopqrstuvwxyz"
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers   = "0123456789"
	special   = "!@#$%^&*()-_=+[]{}|;:,.<>?"
)

var err error //nolint:grouper // ...

func handleError(err error, str string, toPanic bool) {
	if err != nil {
		logger := log.New(os.Stderr, "", 1)
		fatal := ""

		if toPanic {
			fatal = "FATAL::"
		}

		if str != "" {
			err = errors.Join(errors.New("\n"+fatal+str+":"), err) //nolint:err113 // ...
		}

		switch toPanic {
		case true:
			logger.Panicln(err)

		case false:
			logger.Println(err)

		default:
			handleError(errors.New("never"), "not expected values `true` | `false`", true) //nolint:err113 // ...
		}
	}
}

func generatePassword(length int, includeSpecial bool) (string, error) {
	chars := lowercase + uppercase + numbers
	if includeSpecial {
		chars += special
	}

	password := make([]byte, length)
	charsLen := big.NewInt(int64(len(chars)))

	var num *big.Int

	for i := range length {
		num, err = rand.Int(rand.Reader, charsLen)
		if err != nil {
			return "", err
		}
		password[i] = chars[num.Int64()]
	}

	return string(password), nil
}

func main() {
	// --- handle flags --- //
	length := flag.Int("length", 128, "output length (default: 128)")
	count := flag.Int("count", 25, "amount of outputs (default: 25)")
	includeSpecial := flag.Bool("include-special", false, "to include special characters (default: false)")

	flag.Parse()

	// --- main --- //
	out := new(strings.Builder)

	for range *count {
		var s string

		s, err = generatePassword(*length, *includeSpecial)
		handleError(err, "generatePassword", true)

		_, err = out.WriteString(s)
		handleError(err, "generatePassword::WriteString", true)

		_, err = out.WriteString("\n")
		handleError(err, "generatePassword::WriteString", true)
	}

	fmt.Print(out.String())
}
