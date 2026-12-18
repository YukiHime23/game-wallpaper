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
	var comic, art bool
	cfg, err := config.LoadWithOptions("mahjongsoul", os.Args[1:], "MahjongSoul_Wallpaper", config.Options{
		ExtraFlags: func(fs *flag.FlagSet) {
			fs.BoolVar(&comic, "comic", false, "Download Mahjong Soul comics instead of wallpapers")
			fs.BoolVar(&art, "art", false, "Download Mahjong Soul birthday art banners and zip archives")
		},
		DefaultFolder: func() string {
			switch {
			case comic:
				return "MahjongSoul_Comic"
			case art:
				return "MahjongSoul_Art"
			default:
				return "MahjongSoul_Wallpaper"
			}
		},
	})
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Printf("Configuration error: %v", err)
		os.Exit(1)
	}

	if comic && art {
		log.Printf("Configuration error: --comic and --art cannot be used together")
		os.Exit(1)
	}

	var p provider.Provider = provider.NewMahjongSoul()
	switch {
	case comic:
		p = provider.NewMahjongSoulComic()
	case art:
		p = provider.NewMahjongSoulArt()
	}
	os.Exit(runner.RunCLIWithConfig(p, cfg))
}
