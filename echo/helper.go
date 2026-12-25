package main

import (
	_ "embed"
	"encoding/base64"
	"errors"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	//go:embed tmp/pepper-list.txt
	pepperList string
	//go:embed tmp/pepper-string.txt
	pepperString string
)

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

func generateRandomString(salt int) string {
	tSec := time.Now().Unix()
	rg := rand.New(rand.NewPCG(uint64(salt), uint64(tSec))) //nolint:gosec // ...
	pepperListSplit := strings.Split(pepperList, "\n")
	pepperListIndex := int(math.Abs(math.Remainder(float64(rg.Uint64()), float64(len(pepperListSplit)))))
	pepperStringIndex := int(math.Abs(math.Remainder(float64(rg.Uint64()), float64(len(pepperString)))))

	s := new(strings.Builder)

	_, err = s.WriteString(pepperListSplit[pepperListIndex])
	handleError(err, "generateRandomString", true)

	_, err = s.WriteString(pepperString[pepperStringIndex:])
	handleError(err, "generateRandomString", true)

	_, err = s.WriteString(pepperString[0:pepperStringIndex])
	handleError(err, "generateRandomString", true)

	_, err = s.WriteString(pepperListSplit[pepperListIndex])
	handleError(err, "generateRandomString", true)

	b64 := new(strings.Builder)

	_, err = b64.WriteString(base64.StdEncoding.EncodeToString([]byte(s.String())))
	handleError(err, "generateRandomString", true)

	b64Index := int(math.Abs(math.Remainder(float64(rg.Uint64()), float64(len(b64.String())))))

	_, err = b64.WriteString(b64.String()) // Double up
	handleError(err, "generateRandomString", true)

	out := b64.String()[b64Index : b64Index+64]

	return strconv.Itoa(int(tSec)) + out + strconv.Itoa(salt)
}
