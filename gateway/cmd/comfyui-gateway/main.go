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

	"comfyui-gateway/internal/comfygateway"
)

type gatewayConfig struct {
	ListenAddr    string
	ComfyURL      string
	WorkflowDirs  []string
	ClientID      string
	CookieFile    string
	APIToken      string
	ViewSecret    string
	PublicBaseURL string
	ViewTTL       time.Duration
	AllowedIPs    []string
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
		Registry:      registry,
		Comfy:         comfygateway.NewComfyClient(config.ComfyURL, comfyHTTPClient),
		ComfyBaseURL:  config.ComfyURL,
		WorkflowDirs:  config.WorkflowDirs,
		ClientID:      config.ClientID,
		APIToken:      config.APIToken,
		ViewSecret:    config.ViewSecret,
		PublicBaseURL: config.PublicBaseURL,
		ViewTTL:       config.ViewTTL,
		AllowedIPs:    config.AllowedIPs,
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
	server.StartProgress(ctx)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	log.Printf("ComfyUI Gateway 监听 %s，连接 %s，工作流 %d 个，IP 白名单 %d 条", config.ListenAddr, config.ComfyURL, len(registry.List()), len(config.AllowedIPs))
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func loadGatewayConfig(args []string, getenv func(string) string) (gatewayConfig, error) {
	config := gatewayConfig{
		ListenAddr:    envOr(getenv, "YINGCE_COMFY_GATEWAY_ADDR", "127.0.0.1:8799"),
		ComfyURL:      strings.TrimRight(envOr(getenv, "YINGCE_COMFY_URL", "http://127.0.0.1:8188"), "/"),
		WorkflowDirs:  splitWorkflowDirs(envOr(getenv, "YINGCE_COMFY_WORKFLOWS", "./workflows")),
		ClientID:      envOr(getenv, "YINGCE_COMFY_CLIENT_ID", "yingce"),
		CookieFile:    strings.TrimSpace(getenv("YINGCE_COMFY_COOKIE_FILE")),
		APIToken:      strings.TrimSpace(getenv("YINGCE_COMFY_GATEWAY_TOKEN")),
		ViewSecret:    strings.TrimSpace(getenv("YINGCE_COMFY_VIEW_SECRET")),
		PublicBaseURL: strings.TrimRight(strings.TrimSpace(getenv("YINGCE_COMFY_PUBLIC_BASE_URL")), "/"),
		ViewTTL:       30 * time.Minute,
		AllowedIPs:    splitCSV(getenv("YINGCE_COMFY_ALLOWED_IPS")),
	}
	if value := strings.TrimSpace(getenv("YINGCE_COMFY_VIEW_TTL")); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return gatewayConfig{}, errors.New("YINGCE_COMFY_VIEW_TTL 必须是正的时间间隔")
		}
		config.ViewTTL = parsed
	}
	flags := flag.NewFlagSet("comfyui-gateway", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&config.ListenAddr, "listen", config.ListenAddr, "HTTP listen address")
	flags.StringVar(&config.ComfyURL, "comfy", config.ComfyURL, "ComfyUI base URL")
	workflowDirs := strings.Join(config.WorkflowDirs, ",")
	flags.StringVar(&workflowDirs, "workflows", workflowDirs, "comma-separated workflow directories")
	flags.StringVar(&config.ClientID, "client-id", config.ClientID, "ComfyUI client ID")
	flags.StringVar(&config.CookieFile, "cookie-file", config.CookieFile, "Netscape cookie file for authenticated ComfyUI")
	flags.StringVar(&config.APIToken, "api-token", config.APIToken, "bearer token required for Gateway API access")
	flags.StringVar(&config.ViewSecret, "view-secret", config.ViewSecret, "secret used to sign temporary result URLs")
	flags.StringVar(&config.PublicBaseURL, "public-base-url", config.PublicBaseURL, "public Gateway base URL used in result links")
	flags.DurationVar(&config.ViewTTL, "view-ttl", config.ViewTTL, "temporary result URL lifetime")
	allowedIPs := strings.Join(config.AllowedIPs, ",")
	flags.StringVar(&allowedIPs, "allowed-ips", allowedIPs, "comma-separated client IPs or CIDRs allowed to call protected endpoints")
	if err := flags.Parse(args); err != nil {
		return gatewayConfig{}, err
	}
	config.ListenAddr = strings.TrimSpace(config.ListenAddr)
	config.ComfyURL = strings.TrimRight(strings.TrimSpace(config.ComfyURL), "/")
	config.ClientID = strings.TrimSpace(config.ClientID)
	config.CookieFile = strings.TrimSpace(config.CookieFile)
	config.APIToken = strings.TrimSpace(config.APIToken)
	config.ViewSecret = strings.TrimSpace(config.ViewSecret)
	config.PublicBaseURL = strings.TrimRight(strings.TrimSpace(config.PublicBaseURL), "/")
	config.WorkflowDirs = splitWorkflowDirs(workflowDirs)
	config.AllowedIPs = splitCSV(allowedIPs)
	if config.ListenAddr == "" {
		return gatewayConfig{}, errors.New("监听地址不能为空")
	}
	if config.ComfyURL == "" {
		return gatewayConfig{}, errors.New("ComfyUI 地址不能为空")
	}
	if len(config.WorkflowDirs) == 0 {
		return gatewayConfig{}, errors.New("工作流目录不能为空")
	}
	if config.APIToken == "" {
		return gatewayConfig{}, errors.New("YINGCE_COMFY_GATEWAY_TOKEN 不能为空")
	}
	if config.ViewSecret == "" {
		config.ViewSecret = config.APIToken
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
	return splitCSV(value)
}

func splitCSV(value string) []string {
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
