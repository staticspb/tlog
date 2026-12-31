// Direct logging needs no intermediate file.
package main

import (
	"github.com/staticspb/tlog"
	"log"
	"log/slog"
	"os"
)

func main() {
	h := tlog.NewHandler(os.Stdout)
	logger := slog.New(h).With("service", "orders")
	for i := 1; i <= 10; i++ {
		status := 200
		if i == 7 {
			status = 504
		}
		logger.Info("response", "request_id", i, "status", status)
	}
	if err := h.Close(); err != nil {
		log.Fatal(err)
	}
}
