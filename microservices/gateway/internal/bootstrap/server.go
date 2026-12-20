package bootstrap

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func RunHTTPServer(address string, handler http.Handler) error {
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Запуск HTTP-сервера на %s", address)

	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("ошибка HTTP-сервера: %w", err)
	}

	return nil
}
