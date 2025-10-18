package zlm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"time"
)

const (
	Success = 0 // 执行成功
)

type Config struct {
	URL    string
	Secret string
}

type ZLMTranport struct {
	cfg Config
	cli *http.Client
}

func NewZLMTranport() ZLMTranport {
	return ZLMTranport{
		cli: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        30,
				MaxIdleConnsPerHost: 30,
				MaxConnsPerHost:     100,
			},
		},
	}
}

func (ztp ZLMTranport) SetConfig(cfg Config) ZLMTranport {
	ztp.cfg = cfg
	return ztp
}

// 返回json
func (ztp *ZLMTranport) post(path string, data map[string]any, out any) error {
	bodyMap := make(map[string]any)
	if ztp.cfg.Secret != "" {
		bodyMap["secret"] = ztp.cfg.Secret
	}
	maps.Copy(bodyMap, data)
	body, _ := json.Marshal(bodyMap)

	resp, err := ztp.cli.Post(ztp.cfg.URL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

// 返回字节
func (ztp *ZLMTranport) post2(path string, data map[string]any) ([]byte, error) {
	bodyMap := map[string]any{
		"secret": ztp.cfg.Secret,
	}
	maps.Copy(bodyMap, data)
	body, _ := json.Marshal(bodyMap)

	resp, err := ztp.cli.Post(ztp.cfg.URL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (ztp *ZLMTranport) ErrHandle(code int, msg string) error {
	switch code {
	case Success:
		return nil
	default:
		return fmt.Errorf("流媒体错误: %s", msg)
	}
}
