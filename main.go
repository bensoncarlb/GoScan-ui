package main

import (
	"fyne.io/fyne/v2/app"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/config"
	"github.com/bensoncarlb/GoScan-ui/internal/gui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	c := client.New(cfg.ServerURL)

	a := app.New()
	g := gui.New(a, cfg, c)
	g.Run()
}
