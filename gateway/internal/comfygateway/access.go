package comfygateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func parseAllowedClientIPs(values []string) ([]netip.Prefix, error) {
	result := make([]netip.Prefix, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			address, addressErr := netip.ParseAddr(value)
			if addressErr != nil {
				return nil, fmt.Errorf("无效的客户端 IP/CIDR %q", value)
			}
			prefix = netip.PrefixFrom(address, address.BitLen())
		}
		prefix = prefix.Masked()
		key := prefix.String()
		if !seen[key] {
			seen[key] = true
			result = append(result, prefix)
		}
	}
	return result, nil
}

func (s *Server) requireClientIP(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.clientIPAllowed(r) {
			writeNativeError(w, http.StatusForbidden, "forbidden_client", "调用方地址不在 Gateway 白名单")
			return
		}
		next(w, r)
	}
}

func (s *Server) clientIPAllowed(r *http.Request) bool {
	if len(s.allowedPrefixes) == 0 {
		return true
	}
	addressPort, err := netip.ParseAddrPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		return false
	}
	host := addressPort.Addr()
	for _, prefix := range s.allowedPrefixes {
		if prefix.Contains(host.Unmap()) {
			return true
		}
	}
	return false
}

func (s *Server) requireBearer(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.requestAuthorized(r) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="comfyui-gateway"`)
			writeNativeError(w, http.StatusUnauthorized, "unauthorized", "访问令牌无效")
			return
		}
		next(w, r)
	}
}

func (s *Server) requestAuthorized(r *http.Request) bool {
	if s.apiToken == "" {
		return true
	}
	for _, header := range []string{"Authorization", "api-key", "x-api-key"} {
		if token := bearerToken(r.Header.Get(header)); token != "" && s.authorizedToken(token) {
			return true
		}
	}
	return false
}

func (s *Server) authorizedToken(token string) bool {
	token = bearerToken(token)
	if s.apiToken == "" {
		return true
	}
	return hmac.Equal([]byte(token), []byte(s.apiToken))
}

func bearerToken(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 7 && strings.EqualFold(value[:7], "bearer ") {
		return strings.TrimSpace(value[7:])
	}
	return value
}

func (s *Server) signedViewPath(output ComfyOutput) string {
	query := url.Values{}
	query.Set("filename", output.Filename)
	if strings.TrimSpace(output.Subfolder) != "" {
		query.Set("subfolder", output.Subfolder)
	}
	kind := strings.TrimSpace(output.Type)
	if kind == "" {
		kind = "output"
	}
	query.Set("type", kind)
	if s.viewSecret == "" {
		return "/view?" + query.Encode()
	}
	query.Set("exp", strconv.FormatInt(time.Now().Add(s.viewTTL).Unix(), 10))
	query.Set("sig", s.viewSignature(query))
	return "/view?" + query.Encode()
}

func (s *Server) absoluteURL(r *http.Request, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if s.publicBaseURL != "" {
		return s.publicBaseURL + path
	}
	scheme := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if scheme == "" {
		scheme = "http"
		if r.TLS != nil {
			scheme = "https"
		}
	}
	host := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = r.Host
	}
	if host == "" {
		return path
	}
	return scheme + "://" + host + path
}

func (s *Server) viewSignature(query url.Values) string {
	copy := cloneValues(query)
	copy.Del("sig")
	payload := "/view?" + copy.Encode()
	mac := hmac.New(sha256.New, []byte(s.viewSecret))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Server) validViewSignature(query url.Values) bool {
	if s.viewSecret == "" {
		return true
	}
	expiry, err := strconv.ParseInt(strings.TrimSpace(query.Get("exp")), 10, 64)
	if err != nil || time.Now().Unix() > expiry {
		return false
	}
	provided := strings.TrimSpace(query.Get("sig"))
	expected := s.viewSignature(query)
	return hmac.Equal([]byte(provided), []byte(expected))
}

func viewTokenFingerprint(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:8])
}

func cloneValues(values url.Values) url.Values {
	copy := make(url.Values, len(values))
	for key, items := range values {
		copy[key] = append([]string(nil), items...)
	}
	return copy
}
