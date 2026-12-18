# Download Yostar Wallpaper

CLI tools to download official wallpapers from Yostar game websites with SQLite deduplication (pure-Go SQLite, no CGO required).

## Install & Usage

### Azur Lane
- Install: `go install github.com/YukiHime23/go-wallpaper-yostar/cmd/azurlane@latest`
- Run wallpapers: `azurlane --path="AzurLane_Wallpaper"`
- Run 4-koma comics: `azurlane --comic` (defaults to `$HOME/AzurLane_Comic`, or pass `--path="AzurLane_Comic"`)

### Aether Gazer
- Install: `go install github.com/YukiHime23/go-wallpaper-yostar/cmd/aethergazer@latest`
- Run: `aethergazer --path="AetherGazer_Wallpaper"`

### Arknights
- Install: `go install github.com/YukiHime23/go-wallpaper-yostar/cmd/arknights@latest`
- Run wallpapers: `arknights --path="Arknight_Wallpaper"`
- Run sticker packs: `arknights --stickers` (downloads `.zip` packs to `$HOME/Arknights_Stickers`)

### Mahjong Soul
- Install: `go install github.com/YukiHime23/go-wallpaper-yostar/cmd/mahjongsoul@latest`
- Run wallpapers: `mahjongsoul --path="MahjongSoul_Wallpaper"`
- Run comics: `mahjongsoul --comic` (defaults to `$HOME/MahjongSoul_Comic`)
- Run birthday art: `mahjongsoul --art` (downloads banners and `.zip` archives to `$HOME/MahjongSoul_Art`)

> Paginated APIs stream page-by-page (`pageNum`/`size=50`) directly into the download worker pool (except Aether Gazer, which fetches with `size=999`).

## Configuration

Settings are resolved in order: **CLI flags > OS environment variables > `.env` file > defaults**.

| Flag | Env Var | Default | Description |
| --- | --- | --- | --- |
| `--path` | `YOSTAR_PATH` | `<Game>_Wallpaper` (under `$HOME`) | Output directory |
| `--db` | `YOSTAR_DB_PATH` | `$HOME/yostar-gallery.db` | SQLite database path |
| `--workers` | `YOSTAR_WORKERS` | `5` | Concurrent download workers |
| `--queue` | `YOSTAR_QUEUE_SIZE` | `100` | Download queue buffer size |
| `--timeout` | `YOSTAR_TIMEOUT` | `30s` | HTTP request timeout |
| `--env-file` | — | auto-discovered `.env` | Explicit path to `.env` file |

See [.env.example](.env.example) for an example configuration file.

## Testing

```bash
go test -race ./...
```
