package binance

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	baseApiUrl = "https://fapi.binance.com"
)

func (s *Streamer) KeepAliveListenKey(listenKey string) error {
	url := fmt.Sprintf("%s/fapi/v1/listenKey", baseApiUrl)

	req, err := http.NewRequest("PUT", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("X-MBX-APIKEY", s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to refresh listen key: status %d, body: %s", resp.StatusCode, string(body))
	}

	s.Logger.Info("✅ ListenKey Refreshed successfully")
	return nil

}

func (s *Streamer) CreateListenKey() (string, error) {
	// ตรวจสอบชื่อตัวแปรให้ตรงกับที่มี (เช่น fapiBaseURL หรือ s.baseURL)
	url := fmt.Sprintf("%s/fapi/v1/listenKey", "https://fapi.binance.com")

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return "", err
	}
	// Header นี้สำคัญมาก ห้ามลืม!
	req.Header.Set("X-MBX-APIKEY", s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// เช็ค Status Code ถ้าไม่ใช่ 200 (OK) คือพัง
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("create listen key failed: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Parse JSON
	var result map[string]string

	// ✅ เพิ่ม: เช็ค error ตอน Decode ด้วย (Best Practice)
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	// ตรวจสอบว่ามี key จริงไหม
	key, ok := result["listenKey"]
	if !ok {
		return "", fmt.Errorf("response does not contain listenKey")
	}

	s.Logger.Info("🔑 ListenKey Created", "key", key) // log หน่อยจะได้อุ่นใจ
	return key, nil
}
