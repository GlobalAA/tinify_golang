package app

import (
	"github.com/GlobalAA/tinify/internal/config"
	"github.com/GlobalAA/tinify/internal/optimizer"
)

type App struct{}

func (a *App) Start() {
	var configPath string = "config.json"

	config, err := config.NewConfig(configPath)
	if err != nil {
		panic(err)
	}

	opt := optimizer.Optimizer{
		Config:              config,
		AvailableExtensions: []string{".png"},
	}
	opt.InitDefaultAvailableExtensions()

	err = opt.Run()
	if err != nil {
		panic(err)
	}
}
