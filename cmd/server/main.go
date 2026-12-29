package main

import (
	"fmt"
	"log/slog"

	"app.recompile.muninn/internal/pwa"
)

func main() {
	keys, err := pwa.LoadVAPIDKeys()
	if err != nil {
		slog.Error("Error loading VAPID Keys", slog.String("err", err.Error()))
		return
	}

	fmt.Println(keys.PublicKey, "\n", keys.PrivateKey)
}
