package main

import (
	"fmt"
	"log"
	"os"

	"github.com/dipen1510/ai-cloud-platform/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Printf("failed to load configuration: %v", err)
		os.Exit(1)
	}

	fmt.Printf(
		"AI Cloud Platform API starting environment=%s address=%s log_level=%s\n",
		cfg.Environment,
		cfg.Server.Address(),
		cfg.Log.Level,
	)
}
