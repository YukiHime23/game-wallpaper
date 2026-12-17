package main

import (
	"os"

	"github.com/YukiHime23/go-wallpaper-yostar/internal/provider"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/runner"
)

func main() {
	os.Exit(runner.RunCLI(provider.NewMahjongSoul(), os.Args[1:]))
}
