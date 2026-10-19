package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/system"
	feishuGlobal "github.com/koomx/feking/server/plugin/feishu/global"
)

type FeishuService struct {
}

//@function: SendTextMessage
//@description: 发送飞书文字信息
//@params content string发送的文字内容
//@return: err error

func (e *FeishuService) SendTextMessage(userID uint, ids []uint, content string) error {
	if len(ids) == 0 {
		return errors.New("请选择群")
	}
	var rows []system.FeishuAuth
	if err := global.GVA_DB.Where("user_id = ? AND id IN ?", userID, ids).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return errors.New("记录不存在")
	}
	for _, row := range rows {
		timestamp := time.Now().Unix()
		sign, _ := GenSign(row.Token, timestamp)
		msg := map[string]interface{}{
			"timestamp": timestamp,
			"sign":      sign,
			"msg_type":  "text",
			"content": map[string]string{
				"text": content,
			},
		}
		if err := sendTo(row.Url, msg); err != nil {
			return fmt.Errorf("%s: %w", row.Name, err)
		}
	}
	return nil
}

func (e *FeishuService) SendTextTo(ids []uint, content string) error {
	if len(ids) == 0 {
		return errors.New("请选择群")
	}
	var rows []system.FeishuAuth
	if err := global.GVA_DB.Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) != len(ids) {
		return errors.New("飞书群不存在")
	}
	for _, row := range rows {
		timestamp := time.Now().Unix()
		sign, _ := GenSign(row.Token, timestamp)
		msg := map[string]interface{}{
			"timestamp": timestamp,
			"sign":      sign,
			"msg_type":  "text",
			"content": map[string]string{
				"text": content,
			},
		}
		if err := sendTo(row.Url, msg); err != nil {
			return fmt.Errorf("%s: %w", row.Name, err)
		}
	}
	return nil
}

//@function: SendPostMessage
//@description: 发送飞书文字信息
//@params content string发送的文字内容
//@return: err error

func (e *FeishuService) SendPostMessage(content interface{}) (err error) {
	timestamp := time.Now().Unix()
	sign, _ := GenSign(feishuGlobal.GlobalConfig_.Token, timestamp)
	msg := map[string]interface{}{
		"timestamp": timestamp,
		"sign":      sign,
		"msg_type":  "post",
		"content":   content,
	}
	return sendTo(feishuGlobal.GlobalConfig_.Url, msg)
}

func sendTo(url string, msg interface{}) error {
	client := &http.Client{}
	body := bytes.NewBuffer(nil)
	err := json.NewEncoder(body).Encode(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	result, err := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		return fmt.Errorf("send dingTalk message failed, %s", httpError(req, res, result, "http code is not 200"))
	}
	if err != nil {
		return fmt.Errorf("send dingTalk message failed, %s", httpError(req, res, result, err.Error()))
	}

	type response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	var ret response

	if err := json.Unmarshal(result, &ret); err != nil {
		return fmt.Errorf("send feishu message failed, %s", httpError(req, res, result, err.Error()))
	}

	if ret.Code != 0 {
		return fmt.Errorf("send feishu message failed, %s", httpError(req, res, result, ret.Msg))
	}

	return nil
}

func httpError(request *http.Request, response *http.Response, body []byte, error string) string {
	return fmt.Sprintf(
		"http request failure, error: %s, status code: %d, %s %s, body:\n%s",
		error,
		response.StatusCode,
		request.Method,
		request.URL.String(),
		string(body),
	)
}

func GenSign(secret string, timestamp int64) (string, error) {
	//timestamp + key 做sha256, 再进行base64 encode
	stringToSign := fmt.Sprintf("%v", timestamp) + "\n" + secret
	var data []byte
	h := hmac.New(sha256.New, []byte(stringToSign))
	_, err := h.Write(data)
	if err != nil {
		return "", err
	}
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return signature, nil
}
