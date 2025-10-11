+*package handler

import 
(
	"net/http"
	"encoding/json"
	"log"
	"./edinet_api"
	"./analysis"
)

func GetFinancialData(w http.ResponseWriter, r *http.Request)
{
	// 1. メタデータの取得 (範囲指定が必要_未実装)
    date := r.URL.Query().Get("date")
    if date == "" {
        http.Error(w, "dateパラメータが必要です", http.StatusBadRequest)
        return
    }

	// edinet_api.GetDocuments() を呼び出し、docs変数を定義
	docs, err := edinet_api.GetDocuments(date)
    if err != nil {
        http.Error(w, "メタデータの取得に失敗しました", http.StatusInternalServerError)
        return
    }

	// 2. メタデータの内容確認
	var docID string
	if len(docs.Results) > 0 {
    	docID = docs.Results[0].DocID
	}

	if docID == "" {
    	http.Error(w, "指定された日付の書類が見つかりませんでした", http.StatusNotFound)
    	return
	}

	// 3. 提出書類一覧の取得（2のdocIDを用い、edinet_api.GetDocumentFile()を呼び出し、ZIPファイルをダウンロード）
	zipReader, err := edinet_api.GetDocumentFile(docID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
    	return
	}

	// 4. 書類の解析（ZIPファイルの展開とXBRLファイルの抽出）
	financial_data, err := analysis.ExtractXBRLFromZip(zipReader)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 5. JSONレスポンスの作成
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(financialData); err != nil {
    	log.Printf("JSONエンコードエラー: %v", err)
    	http.Error(w, "内部サーバーエラー", http.StatusInternalServerError)
	}
}