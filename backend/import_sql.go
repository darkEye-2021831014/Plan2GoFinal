package main

import (
    "database/sql"
    "fmt"
    "io/ioutil"
    "log"
    "os"

    _ "github.com/go-sql-driver/mysql"
)

func importDatabase() {
    dsn := os.Getenv("DB_URL") // DB_URL from Railway variables
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Read SQL file
    sqlBytes, err := ioutil.ReadFile("dump.sql") // your SQL file path
    if err != nil {
        log.Fatal(err)
    }
    sqlStatements := string(sqlBytes)

    // Execute SQL statements
    _, err = db.Exec(sqlStatements)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Database imported successfully!")
}