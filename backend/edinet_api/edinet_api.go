package edinet_api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// EDINET API レスポンス構造体
type EdinetResponse struct {
	Metadata struct {
		Resultset struct {
			Count int `json:"count"`
		} `json:"resultset"`
	} `json:"metadata"`
	Results []struct {
		DocID      string `json:"docID"`
		SubmitDate string `json:"submitDateTime"`
		FilerName  string `json:"filerName"`
	} `json:"results"`
}

// ✅ EDINET APIから指定期間のデータを取得
func GetDocuments(startDateStr, endDateStr string) ([]EdinetResponse, error) {
	apiKey := strings.TrimSpace(os.Getenv("API_KEY"))
	if apiKey == "" {
		return nil, fmt.Errorf("API_KEYが未設定です。環境変数 API_KEY を設定してください")
	}
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		return nil, fmt.Errorf("開始日のパースに失敗: %v", err)
	}
	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		return nil, fmt.Errorf("終了日のパースに失敗: %v", err)
	}

	var allResponses []EdinetResponse
	client := &http.Client{}

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		date := d.Format("2006-01-02")

		// Azure API Management 互換: クエリは subscription-key（小文字）/Subscription-Key（大文字）両方付与、ヘッダは Ocp-Apim-Subscription-Key
		base := "https://api.edinet-fsa.go.jp/api/v2/documents.json"
		u, _ := neturl.Parse(base)
		q := u.Query()
		q.Set("date", date)
	// type=2: 書類一覧（メタデータのみの type=1 では results が返らない）
	q.Set("type", "2")
		q.Set("subscription-key", apiKey)
		q.Set("Subscription-Key", apiKey)
		u.RawQuery = q.Encode()
		url := u.String()

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			fmt.Println("リクエスト作成エラー:", err)
			continue
		}
		req.Header.Set("User-Agent", "Go EDINET Client")
		// 一部環境ではヘッダー指定が必要なため、併用して送る（重複指定は無害）
		req.Header.Set("Ocp-Apim-Subscription-Key", apiKey)
		req.Header.Set("Subscription-Key", apiKey)
		req.Header.Set("X-API-KEY", apiKey)
		req.Header.Set("X-Api-Key", apiKey)
		// 確認用に長さだけ出力（キー本体はログしない）
		fmt.Printf("Using API key length: %d\n", len(apiKey))

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("リクエスト送信エラー:", err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("[%s] HTTPエラー: %d; レスポンス: %s", date, resp.StatusCode, string(body))
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("レスポンス読み取りエラー:", err)
			continue
		}

		var edinet EdinetResponse
		if err := json.Unmarshal(body, &edinet); err != nil {
			fmt.Println("JSONパースエラー:", err)
			// 調査用に生レスポンスを保存
			_ = os.WriteFile(fmt.Sprintf("edinet_raw_%s_parse_error.json", date), body, 0644)
			continue
		}

		// デバッグ: results が nil/空のケースを記録
		if len(edinet.Results) == 0 {
			suffix := "empty"
			if edinet.Metadata.Resultset.Count > 0 {
				suffix = "count_gt0_but_empty"
			} else if edinet.Metadata.Resultset.Count == 0 {
				suffix = "count0"
			}
			_ = os.WriteFile(fmt.Sprintf("edinet_raw_%s_%s.json", date, suffix), body, 0644)
			fmt.Printf("[%s] データなし: count=%d, results len=0; raw保存済み\n", date, edinet.Metadata.Resultset.Count)
		}

		allResponses = append(allResponses, edinet)
	}

	// 取得処理の最後に、最新の edinet_raw_*.json を1つだけ残して他を削除
	cleanupRawFilesKeepLatest()

	return allResponses, nil
}

func GetDocumentFile(docID string) (io.Reader, error) {
	apikey := strings.TrimSpace(os.Getenv("API_KEY"))
	if apikey == "" {
		return nil, fmt.Errorf("API_KEYが未設定です。環境変数 API_KEY を設定してください")
	}
	// Azure API Management 互換: クエリは subscription-key/Subscription-Key 両方付与
	base := fmt.Sprintf("https://api.edinet-fsa.go.jp/api/v2/documents/%s", docID)
	u, _ := neturl.Parse(base)
	q := u.Query()
	q.Set("type", "1")
	q.Set("subscription-key", apikey)
	q.Set("Subscription-Key", apikey)
	u.RawQuery = q.Encode()
	url := u.String()
	fmt.Println("⬇️ ダウンロード中:", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Ocp-Apim-Subscription-Key", apikey)
	req.Header.Set("Subscription-Key", apikey)
	req.Header.Set("X-API-KEY", apikey)
	req.Header.Set("X-Api-Key", apikey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTPエラー: %d; %s", resp.StatusCode, string(body))
	}

	zipFile := "edinet_doc.zip"
	out, err := os.Create(zipFile)
	if err != nil {
		panic(err)
	}
	io.Copy(out, resp.Body)
	out.Close()
	fmt.Println("✅ ZIP保存完了:", zipFile)
	return os.Open(zipFile)
}

// 最新の edinet_raw_*.json 以外を削除する
func cleanupRawFilesKeepLatest() {
	matches, err := filepath.Glob("edinet_raw_*.json")
	if err != nil || len(matches) <= 1 {
		return
	}
	type fileEntry struct {
		name string
		mod  time.Time
	}
	list := make([]fileEntry, 0, len(matches))
	for _, f := range matches {
		fi, err := os.Stat(f)
		if err != nil {
			continue
		}
		list = append(list, fileEntry{name: f, mod: fi.ModTime()})
	}
	if len(list) <= 1 {
		return
	}
	sort.Slice(list, func(i, j int) bool { return list[i].mod.After(list[j].mod) })
	keep := list[0].name
	removed := 0
	for _, e := range list[1:] {
		if err := os.Remove(e.name); err == nil {
			removed++
		}
	}
	if removed > 0 {
		fmt.Printf("🧹 Cleaned raw files: kept %s, removed %d files\n", keep, removed)
	}
}
