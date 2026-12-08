package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/apadn/lyra/internal/auth"
	"github.com/apadn/lyra/internal/config"
	"github.com/apadn/lyra/internal/scanner"
	"github.com/apadn/lyra/internal/store"
	"github.com/apadn/lyra/internal/subsonic"
	"github.com/apadn/lyra/internal/transcode"
	"github.com/apadn/lyra/internal/web"
)

var version = "1.0.1"

func main() {
	log.SetFlags(log.Ltime)
	cfg := config.Load()

	st, err := store.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()

	crypt, err := auth.NewCipher(cfg.DataDir)
	if err != nil {
		log.Fatalf("初始化密钥失败: %v", err)
	}
	seedAdmin(st, crypt, cfg)

	tr := transcode.New(cfg.FFmpeg)
	if !tr.Available() {
		log.Printf("警告: 未找到 ffmpeg，转码播放不可用")
	}
	sc := scanner.New(cfg, st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go sc.Run(ctx)

	api := subsonic.New(cfg, st, sc, tr, crypt, version)
	mux := http.NewServeMux()
	mux.Handle("/rest/", api)
	mux.Handle("/api/", api)
	mux.Handle("/healthz", api)
	mux.Handle("/", web.Handler())

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Port),
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("Lyra %s 已启动 → http://0.0.0.0:%d  音乐库: %s", version, cfg.Port, cfg.MusicDir)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务异常: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("正在关闭...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}

func seedAdmin(st *store.Store, crypt *auth.Cipher, cfg config.Config) {
	if st.CountUsers() > 0 {
		return
	}
	password := cfg.AdminPass
	generated := false
	if password == "" {
		password = auth.RandomPassword(10)
		generated = true
	}
	if _, err := st.CreateUser(cfg.AdminUser, crypt.Encrypt(password), true, ""); err != nil {
		log.Fatalf("创建管理员失败: %v", err)
	}
	log.Printf("已创建管理员账号: %s / %s", cfg.AdminUser, password)
	if generated {
		path := filepath.Join(cfg.DataDir, "initial-password.txt")
		_ = os.WriteFile(path, []byte("username: "+cfg.AdminUser+"\npassword: "+password+"\n"), 0o600)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Streaming endpoints are high frequency; only trace API mutations.
		if r.Method != http.MethodGet {
			log.Printf("%s %s", r.Method, r.URL.Path)
		}
		next.ServeHTTP(w, r)
	})
}
