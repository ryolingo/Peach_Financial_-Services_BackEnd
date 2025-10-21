package handler

import (
	"encoding/json"
	"log"
	"net/http"
	// "financial-app/edinet_api" と "financial-app/analysis" に置き換える
	"financial-app/mock" 
)

func GetFinancialData(w http.ResponseWriter, r *http.Request) {
	log.Println("APIリクエストを受信しました: /api/financial_data")

	// 1. 書類IDをもらう (ダミー関数を呼び出す)
	docID, err := mock.GetDummyDocuments()
	if err != nil {
		log.Printf("ダミーメタデータの取得に失敗しました: %v", err)
		http.Error(w, "メタデータの取得に失敗しました", http.StatusInternalServerError)
		return
	}
	log.Printf("取得したダミーdocID: %s", docID)

	// 2. 書類本体をもらう (ダミー関数を呼び出す)
	// edinet_api.GetDocumentFile(docID) に置き換える
	zipReader, err := mock.GetDummyDocumentFile(docID)
	if err != nil {
		log.Printf("ダミー書類の取得に失敗しました: %v", err)
		http.Error(w, "書類の取得に失敗しました", http.StatusInternalServerError)
		return
	}
	log.Println("ダミーのZIPファイルを取得しました")

	// 3. 書類を解析してもらう (ダミー関数を呼び出す)
	// analysis.ExtractXBRLFromZip(zipReader) に置き換える
	financialData, err := mock.ExtractDummyData(zipReader)
	if err != nil {
		log.Printf("ダミーデータの解析に失敗しました: %v", err)
		http.Error(w, "書類の解析に失敗しました", http.StatusInternalServerError)
		return
	}
	log.Println("ダミーデータの解析が完了しました")

	// 4. JSONレスポンスの作成（クライアントへの返信）
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(financialData); err != nil {
		log.Printf("JSONエンコードエラー: %v", err)
	}
	log.Println("JSONレスポンスを返却しました")
}