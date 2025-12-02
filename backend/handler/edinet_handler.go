package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"financial-app/edinet_api"
	"math"
)

func GetFinancialData(w http.ResponseWriter, r *http.Request) {
	log.Println("APIリクエストを受信しました: /api/financial_data")

	// 1. EDINET APIから書類リストを取得
	// クエリパラメータから期間を取得（デフォルト値を設定）
	startDate := r.URL.Query().Get("start_date")
	if startDate == "" {
		http.Error(w, "start_dateパラメータが必要です", http.StatusBadRequest)
		return
	}
	endDate := r.URL.Query().Get("end_date")
	if endDate == "" {
		fmt.Println("endDateが空です。startDateと同じに設定します。")
		endDate = startDate
	}
	companyName := r.URL.Query().Get("company_name")
	if companyName == "" {
		http.Error(w, "company_nameパラメータが必要です", http.StatusBadRequest)
		return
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
	
	// 4. 決めた会社名だけのdocIDだけを羅列した配列を作る
	docID, err := edinet_api.CompanydocIDs(docs,companyName)
	if err != nil {
		log.Printf("会社名でのソートを失敗しました: %v", err)
		http.Error(w, "会社名でのソートに失敗しました", http.StatusInternalServerError)
		return
	}
	fmt.Printf("✅ docIDのソートが完了しました %v" ,docID)
	log.Println("✅ docIDのソートが完了しました")


	// 5. 提出書類一覧の取得（4のdocIDを用い、edinet_api.GetDocumentFile()を呼び出し、ZIPファイルをダウンロード）
	zipReader, err := edinet_api.GetDocumentFile(docID)
	if err != nil {
		fmt.Println("EDINETドキュメントファイル取得エラー:", err)
    	return
	}
	fmt.Println("取得したZIPファイル一覧:", zipReader)
	
	// 6. 取得したZIPファイルの展開とXBRLファイルの保存
	err = edinet_api.Meltzip(zipReader)
	if err != nil {
		fmt.Println("ZIPファイル展開エラー:", err)
		return
	}
	fmt.Println("✅ ZIPファイルを展開し、XBRLファイルを保存しました。")

	// 7. XBRLファイルからの抽出(map[string]stringの形で返した)
	results, err := edinet_api.GetXBRLContent(docID)
	if err != nil {
		fmt.Println("XBRLから取り出せませんでした", err)
		return
	}
	fmt.Println("大成功！",results)

	// 8. O-scoreの計算
	oscore, err := edinet_api.Oscore(results)
	if err != nil {
		fmt.Println("Oscoreの計算に失敗しました", err)
		return
	}
	fmt.Printf("Oscoreの計算結果: %.4f\n", oscore)
	log.Printf("Oscoreの計算結果: %.4f\n", oscore)
	fmt.Printf("倒産確率: %.9f%%\n", (1/(1+math.Exp(-oscore)))*100)

	// 9. SAFscoreの計算
	safscore, err := edinet_api.SAFscore(results)
	倒産判別点 := 0.68
	fmt.Println("倒産判別点:", 倒産判別点)
	if err != nil {
		fmt.Println("SAFscoreの計算に失敗しました", err)
		return
	}
	fmt.Printf("SAFscoreの計算結果: %.4f\n", safscore)
	log.Printf("SAFscoreの計算結果: %.4f\n", safscore)
	if safscore < 倒産判別点 {
		fmt.Println("⚠️ 倒産可能性高")
	} else {
		fmt.Println("✅ 倒産可能性低")
	}
  
	f, err := os.OpenFile("output.txt",
	os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if _, err := f.WriteString(fmt.Sprintf("%s | %.4f | %.4f\n", companyName, oscore, safscore)); err != nil {
		panic(err)
	}
}