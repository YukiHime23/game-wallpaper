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
	var stickers bool
	cfg, err := config.LoadWithOptions("arknights", os.Args[1:], "Arknight_Wallpaper", config.Options{
		ExtraFlags: func(fs *flag.FlagSet) {
			fs.BoolVar(&stickers, "stickers", false, "Download Arknights sticker zip packs instead of wallpapers")
		},
		DefaultFolder: func() string {
			if stickers {
				return "Arknights_Stickers"
			}
			return "Arknight_Wallpaper"
		},
	})
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Printf("Configuration error: %v", err)
		os.Exit(1)
	}

	var p provider.Provider = provider.NewArknights()
	if stickers {
		p = provider.NewArknightsStickers()
	}
	os.Exit(runner.RunCLIWithConfig(p, cfg))
}
