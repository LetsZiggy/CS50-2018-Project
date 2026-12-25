package main

// -- STATIC-RESOURCES::START -- //
// unpoly::v0.0.0
// -- STATIC-RESOURCES::END -- //

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	_ "modernc.org/sqlite"
)

var (
	// go embed sql/init.sql
	// initSQL string

	err error
	ok  bool //nolint:gochecknoglobals // ...
)

func main() {
	// --- handle flags --- //
	dbPath := flag.String("db", "", "absolute path to sqlite file")
	salt := flag.Int("salt", 0, "random number")
	certPath := flag.String("cert", "", "absolute path to SSL cert file")
	certKeyPath := flag.String("cert-key", "", "absolute path to SSL cert key file")

	flag.Parse()

	// --- validate paths --- //
	var dbAbsPath string

	dbAbsPath, err = filepath.Abs(*dbPath)
	handleError(err, "main::filepath.Abs", true)

	_, err = os.Stat(dbAbsPath)
	handleError(err, "main::os.Stat", true)

	// --- initialise database --- //
	var db *sql.DB

	db, err = sql.Open("sqlite", dbAbsPath+"?_pragma=foreign_keys(1)")
	handleError(err, "main::sql.Open", true)

	defer func() {
		err = db.Close()
		handleError(err, "main::db.Close", true)
	}()

	// --- main --- //
	_, err = fmt.Println("salt ::", salt) //nolint:forbidigo // ...

	var port string

	port, ok = os.LookupEnv("AIR")
	if !ok {
		port = "8080"
	}

	_, err = fmt.Println("proxy_port :: " + port) //nolint:forbidigo // ...
	handleError(err, "main::fmt.Println", false)

	e := echo.New()
	e.Pre(middleware.HTTPSRedirect())

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
	})

	sc := echo.StartConfig{Address: ":8080"} //nolint:exhaustruct_v5 // ...

	err = sc.StartTLS(context.Background(), e, *certPath, *certKeyPath)
	if err != nil {
		e.Logger.ErrorContext(context.Background(), "failed to start server", "error", err)
	}
}
