package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	/*
		logFile, err := os.OpenFile("logs.txt", os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0755)
		if err != nil {
			log.Println(fmt.Errorf("error while opening logs file: %v proceeding to log to console", err))
			logFile = os.Stdout
		}*/

	logFile := os.Stdout

	logger := log.New(logFile, "", 0)

	myServer := server.CreateServer(logger)

	logger.Fatal(myServer.Server.ListenAndServe())
}
