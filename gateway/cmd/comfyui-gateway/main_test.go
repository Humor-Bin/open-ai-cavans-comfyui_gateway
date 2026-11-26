package main

import (
	"reflect"
	"testing"
)

func TestGatewayConfigDefaults(t *testing.T) {
	config, err := loadGatewayConfig(nil, func(key string) string {
		if key == "YINGCE_COMFY_GATEWAY_TOKEN" {
			return "test-token"
		}
		return ""
	})
	if err != nil {
		t.Fatalf("loadGatewayConfig: %v", err)
	}
	if config.ListenAddr != "127.0.0.1:8799" || config.ComfyURL != "http://127.0.0.1:8188" {
		t.Fatalf("config = %#v", config)
	}
	if config.ClientID != "yingce" || !reflect.DeepEqual(config.WorkflowDirs, []string{"./workflows"}) {
		t.Fatalf("config = %#v", config)
	}
}

func TestGatewayConfigUsesEnvironmentAndDeduplicatesWorkflowDirs(t *testing.T) {
	env := map[string]string{
		"YINGCE_COMFY_GATEWAY_ADDR":  "0.0.0.0:9876",
		"YINGCE_COMFY_URL":           "http://comfy:8188/",
		"YINGCE_COMFY_WORKFLOWS":     "/a,/b, /a ",
		"YINGCE_COMFY_CLIENT_ID":     "canvas-a",
		"YINGCE_COMFY_COOKIE_FILE":   "/run/secrets/comfy.cookies",
		"YINGCE_COMFY_GATEWAY_TOKEN": "test-token",
		"YINGCE_COMFY_ALLOWED_IPS":   "39.97.254.223/32, 10.0.0.0/8",
	}
	config, err := loadGatewayConfig(nil, func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("loadGatewayConfig: %v", err)
	}
	if config.ListenAddr != "0.0.0.0:9876" || config.ComfyURL != "http://comfy:8188" || config.ClientID != "canvas-a" ||
		config.CookieFile != "/run/secrets/comfy.cookies" {
		t.Fatalf("config = %#v", config)
	}
	if !reflect.DeepEqual(config.WorkflowDirs, []string{"/a", "/b"}) {
		t.Fatalf("workflow dirs = %#v", config.WorkflowDirs)
	}
	if !reflect.DeepEqual(config.AllowedIPs, []string{"39.97.254.223/32", "10.0.0.0/8"}) {
		t.Fatalf("allowed IPs = %#v", config.AllowedIPs)
	}
}

func TestGatewayFlagsOverrideEnvironment(t *testing.T) {
	env := map[string]string{
		"YINGCE_COMFY_GATEWAY_ADDR":  "0.0.0.0:9876",
		"YINGCE_COMFY_URL":           "http://comfy-a:8188",
		"YINGCE_COMFY_WORKFLOWS":     "/env",
		"YINGCE_COMFY_CLIENT_ID":     "env-client",
		"YINGCE_COMFY_GATEWAY_TOKEN": "test-token",
	}
	config, err := loadGatewayConfig([]string{
		"-listen", "127.0.0.1:9000",
		"-comfy", "http://comfy-b:8188/",
		"-workflows", "/flag-a,/flag-b",
		"-client-id", "flag-client",
	}, func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("loadGatewayConfig: %v", err)
	}
	if config.ListenAddr != "127.0.0.1:9000" || config.ComfyURL != "http://comfy-b:8188" || config.ClientID != "flag-client" {
		t.Fatalf("config = %#v", config)
	}
	if !reflect.DeepEqual(config.WorkflowDirs, []string{"/flag-a", "/flag-b"}) {
		t.Fatalf("workflow dirs = %#v", config.WorkflowDirs)
	}
}
