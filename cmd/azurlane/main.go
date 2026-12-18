package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"github.com/YukiHime23/go-wallpaper-yostar/internal/config"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/provider"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/runner"
)

func main() {
	var comic bool
	cfg, err := config.LoadWithOptions("azurlane", os.Args[1:], "AzurLane_Wallpaper", config.Options{
		ExtraFlags: func(fs *flag.FlagSet) {
			fs.BoolVar(&comic, "comic", false, "Download Azur Lane 4-koma comics instead of wallpapers")
		},
		DefaultFolder: func() string {
			if comic {
				return "AzurLane_Comic"
			}
			return "AzurLane_Wallpaper"
		},
	})
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Printf("Configuration error: %v", err)
		os.Exit(1)
	}

	var p provider.Provider = provider.NewAzurLane()
	if comic {
		p = provider.NewAzurLaneComic()
	}
	os.Exit(runner.RunCLIWithConfig(p, cfg))
}
