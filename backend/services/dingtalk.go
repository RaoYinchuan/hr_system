package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"hr-system/config"
)

var (
	oapiToken     string
	tokenExpireAt time.Time
	tokenMutex    sync.Mutex
)

type TokenResp struct {
	ErrCode  int    `json:"errcode"`
	ErrMsg   string `json:"errmsg"`
	Token    string `json:"access_token"`
	ExpireIn int    `json:"expires_in"`
}

// GetOapiToken 获取旧版 access_token
func GetOapiToken() (string, error) {
	tokenMutex.Lock()
	defer tokenMutex.Unlock()

	if time.Now().Before(tokenExpireAt) && oapiToken != "" {
		return oapiToken, nil
	}

	if config.DingAppKey == "" || config.DingAppSecret == "" {
		return "", fmt.Errorf("钉钉AppKey或AppSecret未配置")
	}

	url := fmt.Sprintf("https://oapi.dingtalk.com/gettoken?appkey=%s&appsecret=%s",
		config.DingAppKey, config.DingAppSecret)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("获取token失败: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var tokenResp TokenResp
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("解析token失败: %v", err)
	}

	if tokenResp.Token == "" {
		return "", fmt.Errorf("获取token失败: errcode=%d, errmsg=%s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	oapiToken = tokenResp.Token
	tokenExpireAt = time.Now().Add(time.Duration(tokenResp.ExpireIn-300) * time.Second)

	return oapiToken, nil
}

// OapiPost 旧版 API POST 请求封装
func OapiPost(url string, body interface{}) (map[string]interface{}, error) {
	token, err := GetOapiToken()
	if err != nil {
		return nil, err
	}

	fullURL := fmt.Sprintf("%s?access_token=%s", url, token)

	var reqBody io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(data)
	}

	resp, err := http.Post(fullURL, "application/json", reqBody)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	return result, nil
}

// GetUserIdsByMobile 根据手机号批量查询钉钉userId
func GetUserIdsByMobile(mobiles []string) (map[string]string, []map[string]interface{}, error) {
	token, err := GetOapiToken()
	if err != nil {
		return nil, nil, err
	}

	url := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/getbymobile?access_token=%s", token)
	result := make(map[string]string)
	var debugLogs []map[string]interface{}

	for _, mobile := range mobiles {
		body, _ := json.Marshal(map[string]string{"mobile": mobile})
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
		if err != nil {
			debugLogs = append(debugLogs, map[string]interface{}{
				"mobile": mobile, "error": err.Error(),
			})
			continue
		}
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var parsed map[string]interface{}
		if err := json.Unmarshal(respBody, &parsed); err != nil {
			debugLogs = append(debugLogs, map[string]interface{}{
				"mobile": mobile, "error": "parse failed", "raw": string(respBody),
			})
			continue
		}

		// 记录原始返回用于调试
		logEntry := map[string]interface{}{
			"mobile":    mobile,
			"response":  parsed,
		}

		errcode, _ := parsed["errcode"].(float64)
		if errcode != 0 {
			logEntry["errcode"] = errcode
			logEntry["errmsg"] = parsed["errmsg"]
			debugLogs = append(debugLogs, logEntry)
			continue
		}

		if res, ok := parsed["result"].(map[string]interface{}); ok {
			if userid, ok := res["userid"].(string); ok && userid != "" {
				result[mobile] = userid
				logEntry["matched_userid"] = userid
			} else {
				logEntry["note"] = "result中无userid"
			}
		} else {
			logEntry["note"] = "返回中无result字段"
		}

		debugLogs = append(debugLogs, logEntry)
	}

	return result, debugLogs, nil
}



// GetAttendanceList 查询企业考勤打卡结果
func GetAttendanceList(userIds []string, workDateFrom, workDateTo string) (interface{}, error) {
	return OapiPost("https://oapi.dingtalk.com/attendance/list", map[string]interface{}{
		"workDateFrom": workDateFrom,
		"workDateTo":   workDateTo,
		"userIdList":   userIds,
		"offset":       0,
		"limit":        50,
	})
}

// GetAttendanceRecordList 查询考勤打卡记录明细
func GetAttendanceRecordList(userIds []string, checkDateFrom, checkDateTo string) (interface{}, error) {
	return OapiPost("https://oapi.dingtalk.com/attendance/listRecord", map[string]interface{}{
		"userIds":       userIds,
		"checkDateFrom": checkDateFrom,
		"checkDateTo":   checkDateTo,
	})
}