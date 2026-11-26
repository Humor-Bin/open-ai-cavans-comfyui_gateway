package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"yingce/backend/internal/comfygateway"
)

type gatewayConfig struct {
	ListenAddr   string
	ComfyURL     string
	WorkflowDirs []string
	ClientID     string
	CookieFile   string
}

func main() {
	config, err := loadGatewayConfig(os.Args[1:], os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	registry, err := comfygateway.LoadRegistry(config.WorkflowDirs)
	if err != nil {
		log.Fatal(err)
	}
	comfyHTTPClient := &http.Client{Timeout: 2 * time.Minute}
	if config.CookieFile != "" {
		jar, err := comfygateway.LoadComfyCookieJar(config.CookieFile)
		if err != nil {
			log.Fatal(err)
		}
		comfyHTTPClient.Jar = jar
	}
	server, err := comfygateway.NewServer(comfygateway.ServerOptions{
		Registry:     registry,
		Comfy:        comfygateway.NewComfyClient(config.ComfyURL, comfyHTTPClient),
		ComfyBaseURL: config.ComfyURL,
		WorkflowDirs: config.WorkflowDirs,
		ClientID:     config.ClientID,
	})
	if err != nil {
		log.Fatal(err)
	}

	httpServer := &http.Server{
		Addr:              config.ListenAddr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	log.Printf("ComfyUI Gateway 监听 %s，连接 %s，工作流 %d 个", config.ListenAddr, config.ComfyURL, len(registry.List()))
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func loadGatewayConfig(args []string, getenv func(string) string) (gatewayConfig, error) {
	config := gatewayConfig{
		ListenAddr:   envOr(getenv, "YINGCE_COMFY_GATEWAY_ADDR", "127.0.0.1:8799"),
		ComfyURL:     strings.TrimRight(envOr(getenv, "YINGCE_COMFY_URL", "http://127.0.0.1:8188"), "/"),
		WorkflowDirs: splitWorkflowDirs(envOr(getenv, "YINGCE_COMFY_WORKFLOWS", "./workflows")),
		ClientID:     envOr(getenv, "YINGCE_COMFY_CLIENT_ID", "yingce"),
		CookieFile:   strings.TrimSpace(getenv("YINGCE_COMFY_COOKIE_FILE")),
	}
	flags := flag.NewFlagSet("comfyui-gateway", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&config.ListenAddr, "listen", config.ListenAddr, "HTTP listen address")
	flags.StringVar(&config.ComfyURL, "comfy", config.ComfyURL, "ComfyUI base URL")
	workflowDirs := strings.Join(config.WorkflowDirs, ",")
	flags.StringVar(&workflowDirs, "workflows", workflowDirs, "comma-separated workflow directories")
	flags.StringVar(&config.ClientID, "client-id", config.ClientID, "ComfyUI client ID")
	flags.StringVar(&config.CookieFile, "cookie-file", config.CookieFile, "Netscape cookie file for authenticated ComfyUI")
	if err := flags.Parse(args); err != nil {
		return gatewayConfig{}, err
	}
	config.ListenAddr = strings.TrimSpace(config.ListenAddr)
	config.ComfyURL = strings.TrimRight(strings.TrimSpace(config.ComfyURL), "/")
	config.ClientID = strings.TrimSpace(config.ClientID)
	config.CookieFile = strings.TrimSpace(config.CookieFile)
	config.WorkflowDirs = splitWorkflowDirs(workflowDirs)
	if config.ListenAddr == "" {
		return gatewayConfig{}, errors.New("监听地址不能为空")
	}
	if config.ComfyURL == "" {
		return gatewayConfig{}, errors.New("ComfyUI 地址不能为空")
	}
	if len(config.WorkflowDirs) == 0 {
		return gatewayConfig{}, errors.New("工作流目录不能为空")
	}
	return config, nil
}

func envOr(getenv func(string) string, key string, fallback string) string {
	if value := strings.TrimSpace(getenv(key)); value != "" {
		return value
	}
	return fallback
}

func splitWorkflowDirs(value string) []string {
	result := make([]string, 0)
	seen := make(map[string]bool)
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}
