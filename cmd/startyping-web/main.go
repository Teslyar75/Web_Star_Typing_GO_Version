// startyping-web — веб-издание Star Typing (Stage 10b).
//
// Оболочка импортирует чистое Go-ядро github.com/Teslyar75/Go_Web_Star_Typing/pkg/startyping
// и раздаёт /api, SPA из frontend/dist (или встроенную заглушку), /mobile-module/ и /healthz.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Teslyar75/Go_Web_Star_Typing/pkg/startyping"
)

const usage = `startyping-web [флаги]

Веб-сервер Star Typing на чистом Go. Флаги перекрывают переменные окружения.

  -listen                 LISTEN, по умолчанию 127.0.0.1:8090
  -database               DATABASE, файл SQLite
  -data-dir               DATA_DIR, папка данных
  -web-dir                WEB_DIR, корень с frontend/dist
  -dist-dir               DIST_DIR, явная папка собранного фронта
  -mobile-module-dir      MOBILE_MODULE_DIR, сборка MyLingoStar
  -tts-cache-dir          TTS_CACHE_DIR, кэш озвучки
  -desktop-data-dir       DESKTOP_DATA_DIR, профили рабочего стола
  -orion-opencode-url     ORION_OPENCODE_URL, локальный OpenCode для Ориона
  -web-update-url         WEB_UPDATE_URL, мост обновлений веба
  -translate-offline      TRANSLATE_OFFLINE=1, без сетевого перевода
  -secret-key             SECRET_KEY, ключ JWT (не меньше 32 знаков)
`

type cliFlags struct {
	listen           string
	database         string
	dataDir          string
	webDir           string
	distDir          string
	mobileDir        string
	ttsCacheDir      string
	desktopDir       string
	orionOpencodeURL string
	webUpdateURL     string
	translateOffline string
	secretKey        string
}

func main() {
	fs := flag.NewFlagSet("startyping-web", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	var f cliFlags
	fs.StringVar(&f.listen, "listen", "", "адрес HTTP (LISTEN)")
	fs.StringVar(&f.database, "database", "", "файл SQLite (DATABASE)")
	fs.StringVar(&f.dataDir, "data-dir", "", "папка данных (DATA_DIR)")
	fs.StringVar(&f.webDir, "web-dir", "", "корень фронта (WEB_DIR)")
	fs.StringVar(&f.distDir, "dist-dir", "", "папка frontend/dist (DIST_DIR)")
	fs.StringVar(&f.mobileDir, "mobile-module-dir", "", "сборка MyLingoStar (MOBILE_MODULE_DIR)")
	fs.StringVar(&f.ttsCacheDir, "tts-cache-dir", "", "кэш TTS (TTS_CACHE_DIR)")
	fs.StringVar(&f.desktopDir, "desktop-data-dir", "", "профили рабочего стола (DESKTOP_DATA_DIR)")
	fs.StringVar(&f.orionOpencodeURL, "orion-opencode-url", "", "OpenCode для Ориона (ORION_OPENCODE_URL)")
	fs.StringVar(&f.webUpdateURL, "web-update-url", "", "мост обновлений (WEB_UPDATE_URL)")
	fs.StringVar(&f.translateOffline, "translate-offline", "", "отключить сетевой перевод (TRANSLATE_OFFLINE)")
	fs.StringVar(&f.secretKey, "secret-key", "", "ключ JWT (SECRET_KEY)")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, f); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, f cliFlags) error {
	opts, err := optionsFrom(f)
	if err != nil {
		return err
	}
	applyProcessEnv(opts, f)
	slog.Info("запуск startyping-web",
		"listen", opts.Listen,
		"database", opts.Database,
		"dist", opts.DistDir,
		"mobile", opts.MobileDir,
	)
	return startyping.ServeWeb(ctx, opts)
}

func optionsFrom(f cliFlags) (startyping.Options, error) {
	opts := startyping.Options{
		Listen:      firstNonEmpty(f.listen, os.Getenv("LISTEN")),
		Database:    firstNonEmpty(f.database, os.Getenv("DATABASE")),
		DataDir:     firstNonEmpty(f.dataDir, os.Getenv("DATA_DIR"), "data"),
		WebDir:      firstNonEmpty(f.webDir, os.Getenv("WEB_DIR"), "."),
		DistDir:     firstNonEmpty(f.distDir, os.Getenv("DIST_DIR")),
		MobileDir:   firstNonEmpty(f.mobileDir, os.Getenv("MOBILE_MODULE_DIR")),
		TTSCacheDir: firstNonEmpty(f.ttsCacheDir, os.Getenv("TTS_CACHE_DIR")),
		DesktopDir:  firstNonEmpty(f.desktopDir, os.Getenv("DESKTOP_DATA_DIR")),
		SecretKey:   firstNonEmpty(f.secretKey, os.Getenv("SECRET_KEY")),
		PureGo:      true,
	}
	if opts.DistDir == "" {
		opts.DistDir = filepath.Join(opts.WebDir, "frontend", "dist")
	}
	if opts.Listen == "" {
		opts.Listen = "127.0.0.1:8090"
	}
	return opts, nil
}

func applyProcessEnv(opts startyping.Options, f cliFlags) {
	setIf := func(key, value string) {
		if strings.TrimSpace(value) != "" {
			_ = os.Setenv(key, value)
		}
	}
	setIf("LISTEN", opts.Listen)
	setIf("DATABASE", opts.Database)
	setIf("DATA_DIR", opts.DataDir)
	setIf("WEB_DIR", opts.WebDir)
	setIf("DIST_DIR", opts.DistDir)
	setIf("MOBILE_MODULE_DIR", opts.MobileDir)
	setIf("TTS_CACHE_DIR", opts.TTSCacheDir)
	setIf("DESKTOP_DATA_DIR", opts.DesktopDir)
	setIf("ORION_OPENCODE_URL", firstNonEmpty(f.orionOpencodeURL, os.Getenv("ORION_OPENCODE_URL")))
	setIf("WEB_UPDATE_URL", firstNonEmpty(f.webUpdateURL, os.Getenv("WEB_UPDATE_URL")))
	if v := firstNonEmpty(f.translateOffline, os.Getenv("TRANSLATE_OFFLINE")); v != "" {
		_ = os.Setenv("TRANSLATE_OFFLINE", v)
	}
	_ = os.Setenv("PURE_GO", "1")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
