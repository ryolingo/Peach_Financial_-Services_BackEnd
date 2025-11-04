package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"financial-app/edinet_api"
)

func GetFinancialData(w http.ResponseWriter, r *http.Request) {
	log.Println("APIリクエストを受信しました: /api/financial_data")

	// 1. EDINET APIから書類リストを取得
	// クエリパラメータから期間を取得（デフォルト値を設定）
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	if startDate == "" {
		startDate = "2024-10-01"  // 過去の日付に変更
	}
	if endDate == "" {
		endDate = "2024-10-05"    // 短い期間でテスト
	}

	docs, err := edinet_api.GetDocuments(startDate, endDate)
	if err != nil {
		log.Printf("EDINET APIからのデータ取得に失敗しました: %v", err)
		http.Error(w, "メタデータの取得に失敗しました", http.StatusInternalServerError)
		return
	}
	log.Printf("取得した書類数: %d件", len(docs))

	// 2. JSONファイルとして保存
	jsonBytes, err := json.MarshalIndent(docs, "", "  ")
	if err != nil {
		log.Printf("JSON整形エラー: %v", err)
		http.Error(w, "JSON整形に失敗しました", http.StatusInternalServerError)
		return
	}

	err = os.WriteFile("edinet_results.json", jsonBytes, 0644)
	if err != nil {
		log.Printf("ファイル保存エラー: %v", err)
		http.Error(w, "ファイル保存に失敗しました", http.StatusInternalServerError)
		return
	}

	fmt.Println("✅ JSONファイルを保存しました → edinet_results.json")
	log.Println("✅ JSONファイルを保存しました → edinet_results.json")

	// 3. JSONレスポンスの作成（クライアントへの返信）
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(docs); err != nil {
		log.Printf("JSONエンコードエラー: %v", err)
	}
	log.Println("JSONレスポンスを返却しました")
}