package comfygateway

import (
	"bufio"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// LoadComfyCookieJar reads a curl/Netscape cookie file. Cookie values stay in
// memory and are never echoed in errors or gateway responses.
func LoadComfyCookieJar(path string) (http.CookieJar, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("cookie 文件路径不能为空")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开 ComfyUI cookie 文件失败: %w", err)
	}
	defer file.Close()

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("创建 Cookie Jar 失败: %w", err)
	}
	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		httpOnly := strings.HasPrefix(line, "#HttpOnly_")
		if strings.HasPrefix(line, "#") && !httpOnly {
			continue
		}
		if httpOnly {
			line = strings.TrimPrefix(line, "#HttpOnly_")
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 7 {
			return nil, fmt.Errorf("ComfyUI cookie 文件第 %d 行格式无效", lineNumber)
		}
		expires, err := strconv.ParseInt(strings.TrimSpace(fields[4]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("ComfyUI cookie 文件第 %d 行过期时间无效", lineNumber)
		}
		domain := strings.TrimSpace(fields[0])
		secure := strings.EqualFold(strings.TrimSpace(fields[3]), "TRUE")
		scheme := "http"
		if secure {
			scheme = "https"
		}
		target, err := urlForCookieDomain(scheme, domain)
		if err != nil {
			return nil, fmt.Errorf("ComfyUI cookie 文件第 %d 行域名无效: %w", lineNumber, err)
		}
		cookie := &http.Cookie{
			Name:     fields[5],
			Value:    fields[6],
			Path:     fields[2],
			Domain:   domain,
			Secure:   secure,
			HttpOnly: httpOnly,
		}
		if expires > 0 {
			cookie.Expires = timeUnix(expires)
		}
		jar.SetCookies(target, []*http.Cookie{cookie})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取 ComfyUI cookie 文件失败: %w", err)
	}
	return jar, nil
}

func urlForCookieDomain(scheme string, domain string) (*url.URL, error) {
	domain = strings.TrimPrefix(strings.TrimSpace(domain), ".")
	if domain == "" {
		return nil, errors.New("域名为空")
	}
	return url.Parse(scheme + "://" + domain + "/")
}

func timeUnix(seconds int64) time.Time {
	return time.Unix(seconds, 0)
}
