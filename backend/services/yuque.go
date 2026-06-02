package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"hr-system/config"
)

func yuqueGet(url, referer string) (map[string]interface{}, error) {
	if config.YuqueToken == "" {
		return nil, fmt.Errorf("语雀Cookie未配置")
	}

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Cookie", config.YuqueToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36 Edg/148.0.0.0")
	req.Header.Set("x-requested-with", "XMLHttpRequest")

	if referer != "" {
		req.Header.Set("Referer", referer)
	} else {
		req.Header.Set("Referer", "https://yuque.antfin.com/")
	}

	if csrf := extractCsrfToken(config.YuqueToken); csrf != "" {
		req.Header.Set("x-csrf-token", csrf)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("401未授权，请更新语雀Cookie")
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return nil, fmt.Errorf("非JSON(code=%d): %s", resp.StatusCode, snippet)
	}

	return result, nil
}

func extractCsrfToken(cookie string) string {
	re := regexp.MustCompile(`yuque_ctoken=([^;]+)`)
	m := re.FindStringSubmatch(cookie)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func ParseYuqueURL(u string) (string, string, error) {
	u = strings.TrimSpace(u)
	u = strings.TrimRight(u, "/")
	u = strings.ReplaceAll(u, "https://yuque.antfin.com/", "")
	u = strings.ReplaceAll(u, "https://www.yuque.com/", "")
	parts := strings.Split(u, "/")
	if len(parts) < 3 {
		return "", "", fmt.Errorf("URL格式不正确")
	}
	return parts[0] + "/" + parts[1], parts[2], nil
}

func extractBookID(html string) string {
	pats := []string{
		`"bookId"\s*:\s*(\d+)`,
		`"book_id"\s*:\s*(\d+)`,
		`bookId\s*[:=]\s*(\d+)`,
		`book_id\s*[:=]\s*(\d+)`,
		`"book"\s*:\s*\{[^}]*"id"\s*:\s*(\d+)`,
	}
	for _, p := range pats {
		re := regexp.MustCompile(p)
		m := re.FindStringSubmatch(html)
		if len(m) > 1 {
			return m[1]
		}
	}
	return ""
}

func getBookIDFromPage(pageURL string) (string, error) {
	if config.YuqueToken == "" {
		return "", fmt.Errorf("语雀Cookie未配置")
	}
	req, _ := http.NewRequest("GET", pageURL, nil)
	req.Header.Set("Cookie", config.YuqueToken)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "text/html")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求页面失败: %v", err)
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)
	id := extractBookID(string(b))
	if id == "" {
		return "", fmt.Errorf("未从页面中找到book_id")
	}
	log.Printf("从页面提取到book_id: %s", id)
	return id, nil
}

func GetDoc(namespace, docSlug, pageURL string) (map[string]interface{}, error) {
	// 暂时使用硬编码的 book_id，后续再优化
	bookID := "190251211"

	u := fmt.Sprintf(
		"https://yuque.antfin.com/api/docs/%s?include_contributors=true&include_like=true&include_hits=true&merge_dynamic_data=false&book_id=%s",
		docSlug, bookID,
	)
	log.Printf("请求语雀API: %s", u)

	raw, err := yuqueGet(u, pageURL)
	if err != nil {
		return nil, err
	}

	// 语雀返回结构是 { meta:..., data: {...} }
	if data, ok := raw["data"].(map[string]interface{}); ok && data != nil {
		return map[string]interface{}{
			"title":  data["title"],
			"body":   data["content"], // content 是 HTML
			"method": "yuque_api",
			"url":    pageURL,
		}, nil
	}

	return nil, fmt.Errorf("API返回无data: %v", raw)
}

func GetDocByURL(pageURL string) (map[string]interface{}, error) {
	namespace, docSlug, err := ParseYuqueURL(pageURL)
	if err != nil {
		return nil, err
	}

	// 先走API
	data, apiErr := GetDoc(namespace, docSlug, pageURL)
	if apiErr == nil {
		return data, nil
	}

	log.Printf("API获取失败: %v", apiErr)

	// 再走HTML兜底
	html, htmlErr := FetchDocHTML(pageURL)
	if htmlErr == nil {
		html["method"] = "html_fetch"
		return html, nil
	}

	return nil, fmt.Errorf("API失败: %v; HTML失败: %v", apiErr, htmlErr)
}

func FetchDocHTML(pageURL string) (map[string]interface{}, error) {
	if config.YuqueToken == "" {
		return nil, fmt.Errorf("语雀Cookie未配置")
	}

	req, _ := http.NewRequest("GET", pageURL, nil)
	req.Header.Set("Cookie", config.YuqueToken)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Referer", "https://yuque.antfin.com/")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)
	s := string(b)

	return map[string]interface{}{
		"title": extractTitle(s),
		"body":  cleanHTML(s),
		"url":   pageURL,
	}, nil
}

func extractTitle(s string) string {
	re := regexp.MustCompile(`<title[^>]*>(.*?)</title>`)
	m := re.FindStringSubmatch(s)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func cleanHTML(s string) string {
	s = regexp.MustCompile(`<script[\s\S]*?</script>`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`<style[\s\S]*?</style>`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	if len(s) > 10000 {
		s = s[:10000]
	}
	return strings.TrimSpace(s)
}

func GetRepoToc(namespace string) (map[string]interface{}, error) {
	u := fmt.Sprintf("https://yuque.antfin.com/api/v2/repos/%s/toc", namespace)
	return yuqueGet(u, "")
}

func BatchGetDocs(urls []string) []map[string]interface{} {
	var res []map[string]interface{}
	for _, u := range urls {
		item := map[string]interface{}{"url": u}
		data, err := GetDocByURL(u)
		if err != nil {
			item["error"] = err.Error()
		} else {
			if v, ok := data["title"]; ok {
				item["title"] = v
			}
			if v, ok := data["body"]; ok {
				item["body"] = v
				if s, ok := v.(string); ok {
					item["word_count"] = len(s)
				}
			}
		}
		res = append(res, item)
	}
	return res
}
