package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/koomx/feking/server/plugin/flow/model"
	"gorm.io/datatypes"
)

type httpNodeConfig struct {
	Method     string                 `json:"method"`
	URL        string                 `json:"url"`
	Headers    map[string]string      `json:"headers"`
	Query      map[string]string      `json:"query"`
	BodyType   string                 `json:"bodyType"`
	Body       interface{}            `json:"body"`
	TimeoutMS  int                    `json:"timeoutMs"`
	ResultPath string                 `json:"resultPath"`
	ResultKey  string                 `json:"resultKey"`
	Extra      map[string]interface{} `json:"-"`
}

type scriptNodeConfig struct {
	Runner     string                 `json:"runner"`
	Script     string                 `json:"script"`
	TimeoutMS  int                    `json:"timeoutMs"`
	OutputType string                 `json:"outputType"`
	ResultPath string                 `json:"resultPath"`
	ResultKey  string                 `json:"resultKey"`
	Env        map[string]string      `json:"env"`
	WorkDir    string                 `json:"workDir"`
	Extra      map[string]interface{} `json:"-"`
}

var templateRegexp = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

func parseHTTPNodeConfig(raw datatypes.JSON) (httpNodeConfig, error) {
	cfg := httpNodeConfig{
		Method:    http.MethodGet,
		BodyType:  "json",
		TimeoutMS: 15000,
		ResultKey: "httpResult",
		Headers:   map[string]string{},
		Query:     map[string]string{},
	}
	if len(raw) == 0 {
		return cfg, errors.New("HTTP节点缺少配置")
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return cfg, fmt.Errorf("HTTP节点配置格式错误: %w", err)
	}
	cfg.Extra = payload

	if method, ok := payload["method"]; ok {
		cfg.Method = strings.ToUpper(strings.TrimSpace(fmt.Sprint(method)))
	}
	if cfg.Method == "" {
		cfg.Method = http.MethodGet
	}
	if u, ok := payload["url"]; ok {
		cfg.URL = strings.TrimSpace(fmt.Sprint(u))
	}
	if cfg.URL == "" {
		return cfg, errors.New("HTTP节点配置缺少url")
	}
	if timeoutMS, ok := anyToInt(payload["timeoutMs"]); ok && timeoutMS > 0 {
		cfg.TimeoutMS = timeoutMS
	}
	if resultPath, ok := payload["resultPath"]; ok {
		cfg.ResultPath = strings.TrimSpace(fmt.Sprint(resultPath))
	}
	if resultKey, ok := payload["resultKey"]; ok {
		k := strings.TrimSpace(fmt.Sprint(resultKey))
		if k != "" {
			cfg.ResultKey = k
		}
	}
	if bodyType, ok := payload["bodyType"]; ok {
		cfg.BodyType = strings.ToLower(strings.TrimSpace(fmt.Sprint(bodyType)))
	}
	if cfg.BodyType == "" {
		cfg.BodyType = "json"
	}
	cfg.Headers = normalizeStringMap(payload["headers"])
	cfg.Query = normalizeStringMap(payload["query"])
	if body, ok := payload["body"]; ok {
		cfg.Body = body
	}

	return cfg, nil
}

func parseScriptNodeConfig(raw datatypes.JSON) (scriptNodeConfig, error) {
	cfg := scriptNodeConfig{
		Runner:     "auto",
		TimeoutMS:  15000,
		OutputType: "auto",
		ResultKey:  "scriptResult",
		Env:        map[string]string{},
	}
	if len(raw) == 0 {
		return cfg, errors.New("脚本节点缺少配置")
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return cfg, fmt.Errorf("脚本节点配置格式错误: %w", err)
	}
	cfg.Extra = payload

	if runner, ok := payload["runner"]; ok {
		cfg.Runner = strings.ToLower(strings.TrimSpace(fmt.Sprint(runner)))
	}
	if cfg.Runner == "" {
		cfg.Runner = "auto"
	}
	if script, ok := payload["script"]; ok {
		cfg.Script = fmt.Sprint(script)
	}
	if strings.TrimSpace(cfg.Script) == "" {
		return cfg, errors.New("脚本节点配置缺少script")
	}
	if timeoutMS, ok := anyToInt(payload["timeoutMs"]); ok && timeoutMS > 0 {
		cfg.TimeoutMS = timeoutMS
	}
	if outputType, ok := payload["outputType"]; ok {
		cfg.OutputType = strings.ToLower(strings.TrimSpace(fmt.Sprint(outputType)))
	}
	if cfg.OutputType == "" {
		cfg.OutputType = "auto"
	}
	if resultPath, ok := payload["resultPath"]; ok {
		cfg.ResultPath = strings.TrimSpace(fmt.Sprint(resultPath))
	}
	if resultKey, ok := payload["resultKey"]; ok {
		k := strings.TrimSpace(fmt.Sprint(resultKey))
		if k != "" {
			cfg.ResultKey = k
		}
	}
	if workDir, ok := payload["workDir"]; ok {
		cfg.WorkDir = strings.TrimSpace(fmt.Sprint(workDir))
	}
	cfg.Env = normalizeStringMap(payload["env"])

	return cfg, nil
}

func (flowService *FlowService) executeHTTPNode(node model.Node, attr datatypes.JSON) (nextAttr datatypes.JSON, stepAttr datatypes.JSON, err error) {
	cfg, err := parseHTTPNodeConfig(node.Data.HTTPConfig)
	if err != nil {
		return nil, nil, err
	}

	attrMap := jsonToMap(attr)
	realURL := renderTemplateString(cfg.URL, attrMap)
	parsedURL, err := url.Parse(realURL)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP节点URL[%s]不合法: %w", realURL, err)
	}

	resolvedQuery := map[string]string{}
	queryValues := parsedURL.Query()
	for key, value := range cfg.Query {
		resolved := renderTemplateString(value, attrMap)
		resolvedQuery[key] = resolved
		queryValues.Set(key, resolved)
	}
	parsedURL.RawQuery = queryValues.Encode()

	resolvedHeaders := map[string]string{}
	for key, value := range cfg.Headers {
		resolvedHeaders[key] = renderTemplateString(value, attrMap)
	}

	var requestBody interface{}
	var bodyReader io.Reader
	switch strings.ToLower(cfg.BodyType) {
	case "none":
		// no body
	case "text":
		textBody := renderTemplateString(fmt.Sprint(cfg.Body), attrMap)
		requestBody = textBody
		bodyReader = strings.NewReader(textBody)
	default:
		if cfg.Body != nil {
			jsonBody := renderTemplateValue(cfg.Body, attrMap)
			requestBody = jsonBody
			bodyBytes, marshalErr := json.Marshal(jsonBody)
			if marshalErr != nil {
				return nil, nil, fmt.Errorf("HTTP节点Body序列化失败: %w", marshalErr)
			}
			bodyReader = bytes.NewReader(bodyBytes)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.TimeoutMS)*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, cfg.Method, parsedURL.String(), bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP请求构建失败: %w", err)
	}
	for key, value := range resolvedHeaders {
		req.Header.Set(key, value)
	}
	if strings.ToLower(cfg.BodyType) != "text" && strings.ToLower(cfg.BodyType) != "none" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{
		Timeout: time.Duration(cfg.TimeoutMS) * time.Millisecond,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP响应读取失败: %w", err)
	}

	responseBody := parseJSONOrString(respBytes)
	responseHeaders := map[string]string{}
	for key, values := range resp.Header {
		responseHeaders[key] = strings.Join(values, ",")
	}

	responsePayload := map[string]interface{}{
		"statusCode": resp.StatusCode,
		"status":     resp.Status,
		"headers":    responseHeaders,
		"body":       responseBody,
		"rawBody":    string(respBytes),
	}

	resultValue := responseBody
	if strings.TrimSpace(cfg.ResultPath) != "" {
		if v, ok := getValueByPathAny(responsePayload, cfg.ResultPath); ok {
			resultValue = v
		} else if v, ok := getValueByPathAny(responseBody, cfg.ResultPath); ok {
			resultValue = v
		} else {
			resultValue = nil
		}
	}

	nextMap := cloneStringAnyMap(attrMap)
	nextMap["http"] = responsePayload
	nextMap[cfg.ResultKey] = resultValue

	stepMap := map[string]interface{}{
		"request": map[string]interface{}{
			"method":  cfg.Method,
			"url":     parsedURL.String(),
			"headers": resolvedHeaders,
			"query":   resolvedQuery,
			"body":    requestBody,
		},
		"response":  responsePayload,
		"resultKey": cfg.ResultKey,
		"result":    resultValue,
	}

	return mustJSON(nextMap), mustJSON(stepMap), nil
}

func (flowService *FlowService) executeScriptNode(node model.Node, attr datatypes.JSON) (nextAttr datatypes.JSON, stepAttr datatypes.JSON, err error) {
	cfg, err := parseScriptNodeConfig(node.Data.ScriptConfig)
	if err != nil {
		return nil, nil, err
	}

	attrMap := jsonToMap(attr)
	scriptContent := renderTemplateString(cfg.Script, attrMap)
	if strings.TrimSpace(scriptContent) == "" {
		return nil, nil, errors.New("脚本内容为空")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.TimeoutMS)*time.Millisecond)
	defer cancel()

	commandName, commandArgs, err := buildScriptCommand(cfg.Runner, scriptContent)
	if err != nil {
		return nil, nil, err
	}

	cmd := exec.CommandContext(ctx, commandName, commandArgs...)
	if strings.TrimSpace(cfg.WorkDir) != "" {
		cmd.Dir = cfg.WorkDir
	}
	cmd.Env = append(os.Environ(), fmt.Sprintf("FLOW_INPUT_JSON=%s", normalizeJSON(attr, "{}")))
	for key, value := range cfg.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, renderTemplateString(value, attrMap)))
	}

	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	cmd.Stdout = &stdoutBuffer
	cmd.Stderr = &stderrBuffer

	runErr := cmd.Run()
	stdoutText := strings.TrimSpace(stdoutBuffer.String())
	stderrText := strings.TrimSpace(stderrBuffer.String())
	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		return nil, nil, fmt.Errorf("脚本执行失败(exit=%d): %s", exitCode, stderrText)
	}

	outputValue, parseErr := parseScriptOutput(cfg.OutputType, stdoutText)
	if parseErr != nil {
		return nil, nil, parseErr
	}

	resultValue := outputValue
	if strings.TrimSpace(cfg.ResultPath) != "" {
		if v, ok := getValueByPathAny(outputValue, cfg.ResultPath); ok {
			resultValue = v
		} else {
			resultValue = nil
		}
	}

	scriptPayload := map[string]interface{}{
		"runner":   cfg.Runner,
		"stdout":   stdoutText,
		"stderr":   stderrText,
		"exitCode": exitCode,
		"output":   outputValue,
	}

	nextMap := cloneStringAnyMap(attrMap)
	nextMap["script"] = scriptPayload
	nextMap[cfg.ResultKey] = resultValue

	stepMap := map[string]interface{}{
		"script":    scriptContent,
		"runner":    cfg.Runner,
		"stdout":    stdoutText,
		"stderr":    stderrText,
		"resultKey": cfg.ResultKey,
		"result":    resultValue,
		"output":    outputValue,
	}

	return mustJSON(nextMap), mustJSON(stepMap), nil
}

func buildScriptCommand(runner string, scriptContent string) (string, []string, error) {
	switch strings.ToLower(strings.TrimSpace(runner)) {
	case "", "auto":
		if runtime.GOOS == "windows" {
			if _, err := exec.LookPath("powershell"); err == nil {
				return "powershell", []string{"-NoProfile", "-NonInteractive", "-Command", scriptContent}, nil
			}
			if _, err := exec.LookPath("pwsh"); err == nil {
				return "pwsh", []string{"-NoProfile", "-NonInteractive", "-Command", scriptContent}, nil
			}
			return "powershell", []string{"-NoProfile", "-NonInteractive", "-Command", scriptContent}, nil
		}
		return "sh", []string{"-c", scriptContent}, nil
	case "powershell":
		if _, err := exec.LookPath("powershell"); err != nil {
			if _, pwshErr := exec.LookPath("pwsh"); pwshErr == nil {
				return "pwsh", []string{"-NoProfile", "-NonInteractive", "-Command", scriptContent}, nil
			}
		}
		return "powershell", []string{"-NoProfile", "-NonInteractive", "-Command", scriptContent}, nil
	case "pwsh":
		return "pwsh", []string{"-NoProfile", "-NonInteractive", "-Command", scriptContent}, nil
	case "cmd":
		return "cmd", []string{"/C", scriptContent}, nil
	case "bash":
		return "bash", []string{"-lc", scriptContent}, nil
	case "sh":
		return "sh", []string{"-c", scriptContent}, nil
	default:
		return "", nil, fmt.Errorf("不支持的脚本执行器[%s]", runner)
	}
}

func parseScriptOutput(outputType string, stdoutText string) (interface{}, error) {
	mode := strings.ToLower(strings.TrimSpace(outputType))
	if mode == "" {
		mode = "auto"
	}
	switch mode {
	case "text":
		return stdoutText, nil
	case "json":
		if strings.TrimSpace(stdoutText) == "" {
			return map[string]interface{}{}, nil
		}
		var parsed interface{}
		if err := json.Unmarshal([]byte(stdoutText), &parsed); err != nil {
			return nil, fmt.Errorf("脚本输出不是合法JSON: %w", err)
		}
		return parsed, nil
	default:
		if strings.TrimSpace(stdoutText) == "" {
			return "", nil
		}
		var parsed interface{}
		if err := json.Unmarshal([]byte(stdoutText), &parsed); err == nil {
			return parsed, nil
		}
		return stdoutText, nil
	}
}

func normalizeStringMap(raw interface{}) map[string]string {
	result := map[string]string{}
	switch value := raw.(type) {
	case map[string]interface{}:
		for key, v := range value {
			result[key] = fmt.Sprint(v)
		}
	case map[string]string:
		for key, v := range value {
			result[key] = v
		}
	}
	return result
}

func anyToInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case float32:
		return int(v), true
	case json.Number:
		i, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return int(i), true
	case string:
		if strings.TrimSpace(v) == "" {
			return 0, false
		}
		var i int
		_, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &i)
		if err != nil {
			return 0, false
		}
		return i, true
	default:
		return 0, false
	}
}

func jsonToMap(raw datatypes.JSON) map[string]interface{} {
	result := map[string]interface{}{}
	if len(raw) == 0 {
		return result
	}
	_ = json.Unmarshal(raw, &result)
	return result
}

func cloneStringAnyMap(source map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{}
	for key, value := range source {
		result[key] = value
	}
	return result
}

func parseJSONOrString(data []byte) interface{} {
	text := strings.TrimSpace(string(data))
	if text == "" {
		return ""
	}
	var parsed interface{}
	if err := json.Unmarshal([]byte(text), &parsed); err == nil {
		return parsed
	}
	return text
}

func renderTemplateString(tpl string, contextData map[string]interface{}) string {
	if strings.TrimSpace(tpl) == "" {
		return tpl
	}
	return templateRegexp.ReplaceAllStringFunc(tpl, func(match string) string {
		groups := templateRegexp.FindStringSubmatch(match)
		if len(groups) < 2 {
			return match
		}
		path := strings.TrimSpace(groups[1])
		if path == "" {
			return ""
		}
		value, ok := getValueByPathAny(contextData, path)
		if !ok || value == nil {
			return ""
		}
		switch v := value.(type) {
		case string:
			return v
		default:
			b, err := json.Marshal(v)
			if err != nil {
				return fmt.Sprint(v)
			}
			return string(b)
		}
	})
}

func renderTemplateValue(value interface{}, contextData map[string]interface{}) interface{} {
	switch v := value.(type) {
	case string:
		return renderTemplateString(v, contextData)
	case map[string]interface{}:
		result := map[string]interface{}{}
		for key, item := range v {
			result[key] = renderTemplateValue(item, contextData)
		}
		return result
	case []interface{}:
		result := make([]interface{}, 0, len(v))
		for _, item := range v {
			result = append(result, renderTemplateValue(item, contextData))
		}
		return result
	default:
		return v
	}
}

func getValueByPathAny(root interface{}, path string) (interface{}, bool) {
	trimmedPath := strings.TrimSpace(path)
	trimmedPath = strings.TrimPrefix(trimmedPath, "attr.")
	if trimmedPath == "" {
		return root, true
	}

	parts := strings.Split(trimmedPath, ".")
	current := root
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, false
		}
		switch node := current.(type) {
		case map[string]interface{}:
			next, ok := node[part]
			if !ok {
				return nil, false
			}
			current = next
		case []interface{}:
			index, ok := anyToInt(part)
			if !ok || index < 0 || index >= len(node) {
				return nil, false
			}
			current = node[index]
		default:
			return nil, false
		}
	}
	return current, true
}
