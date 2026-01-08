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
	"archive/zip"
	"regexp"
	"encoding/xml"
	"math"
	"strconv"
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
		XbrlFlag    string `json:"xbrlFlag"`
		DocTypeCode string `json:"docTypeCode"`
	} `json:"results"`
}
// 必要なXML要素構造体
type GenericElement struct {
	XMLName    xml.Name
	UnitRef    string `xml:"unitRef,attr"`
	ContextRef string `xml:"contextRef,attr"`
	Decimals   string `xml:"decimals,attr"`
	Value      string `xml:",chardata"`
}

// 営業CFに該当するタグ一覧
var OperatingCFTags = []string{
	"NetCashProvidedByUsedInOperatingActivitiesSummaryOfBusinessResults",
	"NetCashProvidedByUsedInOperatingActivities",
	"NetCashProvidedByOperatingActivities",

	// IFRS
	"CashFlowsFromUsedInOperatingActivitiesIFRSSummaryOfBusinessResults",
	"CashFlowsFromUsedInOperatingActivities",
	"CashFlowsFromOperatingActivities",

	// US GAAP
	"NetCashProvidedByUsedInOperatingActivitiesUSGAAPSummaryOfBusinessResults",
	"NetCashProvidedByUsedInOperatingActivitiesUSGAAP",
	"NetCashProvidedByOperatingActivitiesUSGAAP",
}

// 当期純利益に該当するタグ一覧（これを追加！）
var netIncomeTags = []string{
	"NetIncomeLossSummaryOfBusinessResults",
    "ProfitLossAttributableToOwnersOfParent", // ←三井・三菱はこれ！
    "ProfitLossAttributableToOwnersOfParentSummaryOfBusinessResults",
    "NetIncome",
    "ProfitLoss",
}

// 利益剰余金に該当するタグ一覧
var retainedEarningsTags = []string{
    "RetainedEarnings",
    "RetainedEarningsAccumulated",
    "RetainedEarningsSummaryOfBusinessResults",
    "ProfitLossAccumulated",
    "RetainedEarningsIFRS",
    "RetainedEarningsBroughtForward",
    "RetainedEarningsCarriedForward",
    "OtherComponentsOfEquity",
}

//税引前当期利益に該当するタグ一覧
var preTaxIncomeTags = []string{
    "ProfitLossBeforeTax",
    "ProfitLossBeforeIncomeTaxesSummaryOfBusinessResults",
    "ProfitBeforeTax",
    "IncomeLossFromContinuingOperationsBeforeIncomeTaxes",
    "ProfitLossBeforeTaxIFRS",
    "ProfitLossBeforeIncomeTaxIFRS",
	"IncomeBeforeIncomeTaxes",//日本電解株式会社
}

//棚卸資産に該当するタグ一覧
var inventoryTags = []string{
    "Inventories",
    "InventoriesSummaryOfBusinessResults",
    "InventoryNet",
    "InventoryAndOtherCurrentAssets",
    "InventoryAssets",
    "InventoriesNet",
    "InventoriesIFRS",
	"InventoriesCAIFRS",//TOYOTA
}

//支払利息に該当するタグ一覧
var interestExpenseTags = []string{
    "InterestExpense",
    "InterestExpenses",
    "InterestAndDividendIncomeExpenses",
    "FinanceCosts",
    "FinanceCost",
    "InterestExpenseSummaryOfBusinessResults",
    "InterestPaid",
    "FinanceCostsIFRS",
	"InterestExpensesNOE",//TOYOTA
}

//社債利息に該当するタグ一覧　使ってない！
var bondInterestTags = []string{
    "BondInterest",
    "InterestOnBonds",
    "InterestExpensesBonds",
    "InterestPaidOnBonds",
    "BondInterestExpense",
	"BondInterestExpenses",
    "InterestOnBonds",
    "InterestExpensesOnCorporateBonds",
}

//手形売却損に該当するタグ一覧　使ってない！
var noteLossTags = []string{
    "LossOnSaleOfNotes",
    "LossOnDiscountingBills",
	"LossOnSalesOfNotesReceivable",
    "LossOnSaleOfReceivables",
    "LossOnFactoring",
    "LossesOnSalesOfBillsReceivable",
}

// 売上高に該当するタグ一覧（修正版）
var salesTags = []string{
    "NetSales",
    "NetSalesSummaryOfBusinessResults",
    "OperatingRevenue",
    "OperatingRevenues",
    "OperatingRevenuesSummaryOfBusinessResults",
    // ▼ 追加: 不動産業界などでよく使われる連番タグ
    "OperatingRevenue1",
    "OperatingRevenue2", 

    "RevenueFromOperations",
    "Revenue",
    "Revenues",
    "RevenueIFRS",


    "RevenueIFRS",
    "RevenueFromContractsWithCustomersIFRS",
    "RevenueFromSaleOfGoodsIFRS",
    "RevenueFromRenderingOfServicesIFRS",
    "SalesRevenueNet",
    "SalesRevenueGoodsNet",
    "SalesRevenueServicesNet",
    "RevenuesUSGAAP",
    "RevenueFromContractWithCustomerExcludingAssessedTax",
}
//完成品に該当するタグ一覧
var finishedGoodsTags = []string{
	"FinishedGoods",
	"MerchandiseAndFinishedGoods",
}
//仕掛品に該当するタグ一覧
var workInProcessTags = []string{
	"WorkInProcess",
}
//原材料に該当するタグ一覧
var rawMaterialsTags = []string{
	"RawMaterials",
	"RawMaterialsAndSupplies",
}
// タグ一覧に含まれているか(func GetXBRLContent()にて使用)
func containsTag(tag string, list []string) bool {
	for _, t := range list {
		if t == tag {
			return true
		}
	}
	return false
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

func GetDocumentFile(docIDs []string) ([]string, error) {
	apikey := os.Getenv("API_KEY")
	var allFiles []string
	for _, docID := range docIDs {
		fmt.Println("取得するdocID:", docID)
	url := fmt.Sprintf("https://api.edinet-fsa.go.jp/api/v2/documents/%s?type=1&Subscription-Key=%s", docID, apikey)
	fmt.Println("⬇️ ダウンロード中:", url)

	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTPエラー: %d\n%s", resp.StatusCode, body)
	}

	zipFile := fmt.Sprintf("edinet_%s_doc.zip", docID)

	out, err := os.Create(zipFile)
	if err != nil {
		panic(err)
	}
	io.Copy(out, resp.Body)
	out.Close()
	allFiles = append(allFiles,zipFile)
}
	fmt.Println(allFiles)
	return allFiles, nil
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

// 会社名から接頭辞と接尾辞を除去するヘルパー関数
func normalizeCompanyName(name string) string {
	// よくある接頭辞を除去
	prefixes := []string{"株式会社", "有限会社", "合同会社", "合資会社", "合名会社", "一般社団法人", "一般財団法人", "公益社団法人", "公益財団法人"}
	normalized := name
	for _, prefix := range prefixes {
		if strings.HasPrefix(normalized, prefix) {
			normalized = strings.TrimPrefix(normalized, prefix)
			break
		}
	}
	
	// よくある接尾辞を除去
	suffixes := []string{"株式会社", "有限会社", "合同会社", "合資会社", "合名会社", "（株）", "（有）", "（合）", "（合資）", "（合名）"}
	for _, suffix := range suffixes {
		if strings.HasSuffix(normalized, suffix) {
			normalized = strings.TrimSuffix(normalized, suffix)
			break
		}
	}
	
	// 前後の空白を除去
	normalized = strings.TrimSpace(normalized)
	return normalized
}

//docIDを会社名を使ってソートをする（部分一致対応、接頭辞無視）
func CompanydocIDs(docs []EdinetResponse, companyName string) ([]string, error) {
	var docID []string
	var foundNames []string // デバッグ用：見つかった会社名のリスト
	
	// 検索用の会社名を正規化（接頭辞を除去）
	normalizedCompanyName := normalizeCompanyName(companyName)
	
	if len(docs) > 0 {
		for day := 0; day < len(docs); day++ {
			for i := 0; i < len(docs[day].Results); i++ {
				if (docs[day].Results[i].XbrlFlag == "1" && docs[day].Results[i].DocTypeCode == "120") {
					filerName := docs[day].Results[i].FilerName
					normalizedFilerName := normalizeCompanyName(filerName)
					
					// 完全一致（正規化後）
					if normalizedFilerName == normalizedCompanyName || filerName == companyName {
						docID = append(docID, docs[day].Results[i].DocID)
						if !contains(foundNames, filerName) {
							foundNames = append(foundNames, filerName)
						}
					} else {
						// 部分一致を試す（正規化後の会社名が含まれているか）
						if strings.Contains(normalizedFilerName, normalizedCompanyName) || 
						   strings.Contains(normalizedCompanyName, normalizedFilerName) ||
						   strings.Contains(filerName, companyName) || 
						   strings.Contains(companyName, filerName) {
							docID = append(docID, docs[day].Results[i].DocID)
							if !contains(foundNames, filerName) {
								foundNames = append(foundNames, filerName)
							}
						}
					}
				}
			}
		}
	}
	
	if len(docID) == 0 {
		// デバッグ情報：類似する会社名を探す
		var similarNames []string
		if len(docs) > 0 {
			for day := 0; day < len(docs); day++ {
				for i := 0; i < len(docs[day].Results); i++ {
					if docs[day].Results[i].XbrlFlag == "1" && docs[day].Results[i].DocTypeCode == "120" {
						filerName := docs[day].Results[i].FilerName
						// 会社名の一部が含まれているかチェック（2文字以上）
						if len(companyName) >= 2 {
							for j := 0; j <= len(companyName)-2; j++ {
								substr := companyName[j:min(j+3, len(companyName))]
								if len(substr) >= 2 && strings.Contains(filerName, substr) {
									if !contains(similarNames, filerName) {
										similarNames = append(similarNames, filerName)
									}
									break
								}
							}
						}
					}
				}
			}
		}
		if len(similarNames) > 0 {
			return nil, fmt.Errorf("len(docID) == 0 (類似する会社名: %v)", similarNames[:min(5, len(similarNames))])
		}
		return nil, fmt.Errorf("len(docID) == 0")
	}
	
	// 重複を除去
	uniqueDocIDs := make(map[string]bool)
	var uniqueDocIDList []string
	for _, id := range docID {
		if !uniqueDocIDs[id] {
			uniqueDocIDs[id] = true
			uniqueDocIDList = append(uniqueDocIDList, id)
		}
	}
	
	if len(foundNames) > 0 {
		fmt.Printf("   見つかった会社名: %v\n", foundNames)
	}
	
	return uniqueDocIDList, nil
}

// 証券コードでdocIDを取得する関数
// すべてのdocIDを取得し、XBRLから証券コードを抽出してマッチング
func CompanydocIDsBySecurityCode(docs []EdinetResponse, securityCode string) ([]string, error) {
	var matchedDocIDs []string
	
	// まず、すべての有価証券報告書のdocIDを取得
	var allDocIDs []string
	for _, doc := range docs {
		for _, result := range doc.Results {
			if result.XbrlFlag == "1" && result.DocTypeCode == "120" {
				allDocIDs = append(allDocIDs, result.DocID)
			}
		}
	}
	
	if len(allDocIDs) == 0 {
		return nil, fmt.Errorf("有価証券報告書が見つかりません")
	}
	
	// 各docIDのXBRLから証券コードを抽出してマッチング
	// 注意: これは時間がかかる可能性があるため、必要に応じて最適化が必要
	fmt.Printf("証券コード %s でマッチング中... (%d件のdocIDを確認)\n", securityCode, len(allDocIDs))
	
	// バッチ処理: 一度にすべてのdocIDを処理するのではなく、必要に応じて最適化
	// ここでは簡易実装として、最初の100件まで確認
	maxCheck := 100
	if len(allDocIDs) > maxCheck {
		fmt.Printf("警告: docIDが多すぎます。最初の%d件のみ確認します\n", maxCheck)
		allDocIDs = allDocIDs[:maxCheck]
	}
	
	for i, docID := range allDocIDs {
		if (i+1)%10 == 0 {
			fmt.Printf("  進捗: %d/%d\n", i+1, len(allDocIDs))
		}
		
		// XBRLファイルから証券コードを抽出
		securityCodeFromXBRL, err := ExtractSecurityCodeFromXBRL(docID)
		if err != nil {
			// エラーは無視して続行（一部のファイルが読めない可能性がある）
			continue
		}
		
		// 証券コードが一致するか確認
		if securityCodeFromXBRL == securityCode {
			matchedDocIDs = append(matchedDocIDs, docID)
			fmt.Printf("  ✅ マッチ: docID=%s, 証券コード=%s\n", docID, securityCodeFromXBRL)
		}
	}
	
	if len(matchedDocIDs) == 0 {
		return nil, fmt.Errorf("証券コード %s に一致するdocIDが見つかりませんでした", securityCode)
	}
	
	return matchedDocIDs, nil
}

// XBRLファイルから証券コードを抽出するヘルパー関数（公開関数）
func ExtractSecurityCodeFromXBRL(docID string) (string, error) {
	// XBRLファイルのあるフォルダ
	xbrlDir := filepath.Join("extracted_edinet_" + docID, "XBRL", "PublicDoc")
	
	// フォルダ内の .xbrl ファイルを探す
	files, err := filepath.Glob(filepath.Join(xbrlDir, "*.xbrl"))
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("XBRLファイルが見つかりません")
	}
	
	// 最初のXBRLファイルを開く
	file, err := os.Open(files[0])
	if err != nil {
		return "", err
	}
	defer file.Close()
	
	decoder := xml.NewDecoder(file)
	
	for {
		tok, err := decoder.Token()
		if err != nil {
			break
		}
		switch se := tok.(type) {
		case xml.StartElement:
			if se.Name.Local == "SecurityCodeDEI" {
				var elem GenericElement
				decoder.DecodeElement(&elem, &se)
				if strings.Contains(elem.ContextRef, "FilingDateInstant") {
					return elem.Value, nil
				}
			}
		}
	}
	
	return "", fmt.Errorf("証券コードが見つかりませんでした")
}

// ヘルパー関数
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
//zipの解凍
func Meltzip(Docs []string) error {
	for _, docs := range Docs {
		r, err := zip.OpenReader(docs)
		if err != nil {
			return err
		}
		defer r.Close()

		for _, f := range r.File {
			if !strings.HasSuffix(f.Name, ".xbrl")  {
				continue // .xbrl以外はスキップ
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			newdocs := docs[:len(docs)-8]
			dest := "./extracted_" + newdocs
			path := filepath.Join(dest, f.Name)
			if f.FileInfo().IsDir() {
				if err := os.MkdirAll(path, f.Mode()); err != nil {
					return err
				}
				continue
			}

			//親ディレクトリを作成
			if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
				return err
			}

			//ファイル作成
			outFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return err
			}
			defer outFile.Close()

			//内容コピー
			if _, err := io.Copy(outFile, rc); err != nil {
				return err
			}
		}
	}

	return nil
}
//XBRLの中身の情報を取得する
func GetXBRLContent(docIDs []string) ([]map[string]string,error) {
	var allResults []map[string]string
	for _, docID := range docIDs {
		// XBRLファイルのあるフォルダ
		xbrlDir := filepath.Join("extracted_edinet_" + docID, "XBRL", "PublicDoc")

		// フォルダ内の .xbrl ファイルを探す
		files, err := filepath.Glob(filepath.Join(xbrlDir, "*.xbrl"))
		if err != nil {
			fmt.Printf("XBRLファイル検索エラー: %v", err)
			return nil,err
		}
		if len(files) == 0 {
			fmt.Printf("XBRLファイルが見つかりません: %s", xbrlDir)
			return nil,err
		}

		// 最初のXBRLファイルを開く
		file, err := os.Open(files[0])
		if err != nil {
			fmt.Printf("ファイルオープンエラー: %v", err)
			return nil,err
		}
		defer file.Close()

		decoder := xml.NewDecoder(file)

		results := map[string]string{
			"会社名":    "",
			"証券コード": "",
			"提出日時":  "",
			"本店所在地":    "",
			"総資産":    "",
			"負債総額":  "",
			"純資産":    "",
			"当期純利益": "",
			"流動資産":   "",
			"流動負債":   "",
			"営業キャッシュフロー": "",
			"前期純利益":  "",
			//"減価償却費":  "",
			"利益剰余金合計": "",
			"税引前当期利益": "",
			"棚卸資産":   "",
			"支払利息":   "",
			"社債利息":   "",
			"手形売却損": "",
			"売上高":    "",
			"完成品(棚卸資産)": "",
			"仕掛品(棚卸資産)": "",
			"原材料(棚卸資産)": "",
			//"その他(棚卸資産)": "",
		}

		for {
			tok, err := decoder.Token()
			if err != nil {
				break
			}
			switch se := tok.(type) {
			case xml.StartElement:
				var elem GenericElement

				if se.Name.Local == "Liabilities" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["負債総額"] = elem.Value
					}
				}

				if se.Name.Local == "NetAssets" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["純資産"] = elem.Value
					}
				}

				if containsTag(se.Name.Local, netIncomeTags) {
					decoder.DecodeElement(&elem, &se)
					
					// 今期
					if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						if results["当期純利益"] == "" {
							results["当期純利益"] = elem.Value
						}
					}
					
					// 前期
					if strings.Contains(elem.ContextRef, "Prior1YearDuration") {
						if results["前期純利益"] == "" {
							results["前期純利益"] = elem.Value
						}
					}
				}	
				if se.Name.Local == "Assets"  {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["総資産"] = elem.Value
					}
				}

				if se.Name.Local == "AddressOfRegisteredHeadquarterCoverPage" {
					decoder.DecodeElement(&elem, &se)
				
					// 都道府県名だけを抽出
					re := regexp.MustCompile(`^(東京都|北海道|(?:京都|大阪)府|.{2,3}県)`)
					match := re.FindString(elem.Value)
					if match != "" {
						// ローマ字に変換する
						prefMap := map[string]string{
							"北海道":  "Hokkaido",
							"青森県":  "Aomori",
							"岩手県":  "Iwate",
							"宮城県":  "Miyagi",
							"秋田県":  "Akita",
							"山形県":  "Yamagata",
							"福島県":  "Fukushima",
							"茨城県":  "Ibaraki",
							"栃木県":  "Tochigi",
							"群馬県":  "Gunma",
							"埼玉県":  "Saitama",
							"千葉県":  "Chiba",
							"東京都":  "Tokyo",
							"神奈川県": "Kanagawa",
							"新潟県":  "Niigata",
							"富山県":  "Toyama",
							"石川県":  "Ishikawa",
							"福井県":  "Fukui",
							"山梨県":  "Yamanashi",
							"長野県":  "Nagano",
							"岐阜県":  "Gifu",
							"静岡県":  "Shizuoka",
							"愛知県":  "Aichi",
							"三重県":  "Mie",
							"滋賀県":  "Shiga",
							"京都府":  "Kyoto",
							"大阪府":  "Osaka",
							"兵庫県":  "Hyogo",
							"奈良県":  "Nara",
							"和歌山県": "Wakayama",
							"鳥取県":  "Tottori",
							"島根県":  "Shimane",
							"岡山県":  "Okayama",
							"広島県":  "Hiroshima",
							"山口県":  "Yamaguchi",
							"徳島県":  "Tokushima",
							"香川県":  "Kagawa",
							"愛媛県":  "Ehime",
							"高知県":  "Kochi",
							"福岡県":  "Fukuoka",
							"佐賀県":  "Saga",
							"長崎県":  "Nagasaki",
							"熊本県":  "Kumamoto",
							"大分県":  "Oita",
							"宮崎県":  "Miyazaki",
							"鹿児島県": "Kagoshima",
							"沖縄県":  "Okinawa",
						}
				
						if roman, ok := prefMap[match]; ok {
							results["本店所在地"] = roman
						} else {
							results["本店所在地"] = match
						}
					} else {
						results["本店所在地"] = elem.Value // もし抽出失敗したら全体を残す
					}
				}
				

				if se.Name.Local == "CurrentAssets"  {
					decoder.DecodeElement(&elem, &se)
					
					results["流動資産"] = elem.Value
					
				}
				
				if se.Name.Local == "CurrentLiabilities" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["流動負債"] = elem.Value
					}
				}

				if containsTag(se.Name.Local, OperatingCFTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						results["営業キャッシュフロー"] = elem.Value
					}
				}
				
				

				if se.Name.Local == "CompanyNameCoverPage" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "FilingDateInstant") {
						results["会社名"] = elem.Value
					}
				}

				// 証券コードを抽出
				if se.Name.Local == "SecurityCodeDEI" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "FilingDateInstant") {
						results["証券コード"] = elem.Value
					}
				}

				if se.Name.Local == "FilingDateCoverPage" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "FilingDateInstant") {
						results["提出日時"] = elem.Value
					}
				}
/*
				if se.Name.Local == "DepreciationAndAmortizationOperatingExpensesIFRS" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						results["減価償却費"] = elem.Value
					}
				}*/

				if containsTag(se.Name.Local, retainedEarningsTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["利益剰余金合計"] = elem.Value
					}
				}

				if containsTag(se.Name.Local, preTaxIncomeTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						results["税引前当期利益"] = elem.Value
					}
				}

				if containsTag(se.Name.Local, inventoryTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["棚卸資産"] = elem.Value
					} 
				}
				if containsTag(se.Name.Local, finishedGoodsTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["完成品(棚卸資産)"] = elem.Value
					}
				}
				if containsTag(se.Name.Local, workInProcessTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["仕掛品(棚卸資産)"] = elem.Value
					}
				}
				if containsTag(se.Name.Local, rawMaterialsTags) {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["原材料(棚卸資産)"] = elem.Value
					}
				}
				/*if se.Name.Local == "OtherCA" {
					decoder.DecodeElement(&elem, &se)
					if strings.Contains(elem.ContextRef, "CurrentYearInstant") {
						results["その他(棚卸資産)"] = elem.Value
					}
				}*/
				

				if containsTag(se.Name.Local, interestExpenseTags) {
					decoder.DecodeElement(&elem, &se)
					//if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						results["支払利息"] = elem.Value
					//}
				}

				if containsTag(se.Name.Local, bondInterestTags) {
					decoder.DecodeElement(&elem, &se)
					//if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						results["社債利息"] = elem.Value
					//}
				}

				if containsTag(se.Name.Local, noteLossTags) {
					decoder.DecodeElement(&elem, &se)
					//if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						results["手形売却損"] = elem.Value
					//}
				}

				if containsTag(se.Name.Local, salesTags) {
					decoder.DecodeElement(&elem, &se)
					
					// コンテキストが「今期」かチェック（細かい名前の違いを吸収するため部分一致推奨）
					if strings.Contains(elem.ContextRef, "CurrentYearDuration") {
						// ★重要：すでに数値が入っているなら上書きしない（優先度の高いタグを先に拾ったと仮定）
						// または、今拾った値が「空文字以外」なら採用する
						if results["売上高"] == "" && elem.Value != "" {
							results["売上高"] = elem.Value
						}
					}
				}
			}
		}

		fmt.Println("──────────────────────────────")
		fmt.Println("📄 docID:", docID)
		for k, v := range results {
			if v != "" {
				fmt.Printf("%s: %s \n", k, v)
			} else {
				fmt.Printf("%s: （該当データなし）\n", k)
			}
		}

		allResults = append(allResults,results)
	}
	return allResults,nil
}
//Oscoreを計算する
func Oscore(data []map[string]string) (float64, error) {


	// 使うキー一覧
	keys := []string{
		"総資産",
		"負債総額",
		"当期純利益",
		"流動資産",
		"流動負債",
		"営業キャッシュフロー",
		"前期純利益",
	}

	// float64 の値を入れるマップ
	values := make(map[string]float64)

	// --- 当期データ data[0] ---
	for _, k := range keys {
		v := data[0][k]
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, fmt.Errorf("%s の数値変換に失敗（当期）: %v", k, err)
		}
		values[k] = f
	}

	// --- 値を取り出す ---
	総資産 := values["総資産"]
	負債総額 := values["負債総額"]
	当期純利益 := values["当期純利益"]
	流動資産 := values["流動資産"]
	流動負債 := values["流動負債"]
	営業CF := values["営業キャッシュフロー"]
	前期純利益 := values["前期純利益"]

	if 総資産 == 0 {
		return 0, fmt.Errorf("総資産が 0 です")
	}

	GNP物価水準指数 := 1.0 // 仮の値

	// --- X1〜X9 ---
	X1 := math.Log(総資産 / GNP物価水準指数)
	X2 := 負債総額 / 総資産
	X3 := (流動資産 - 流動負債) / 総資産

	X4 := 0.0
	if 流動資産 != 0 {
		X4 = 流動負債 / 流動資産
	}

	var X5 float64
	if 負債総額 > 総資産 {
		X5 = 1
	} else {
		X5 = 0
	}

	X6 := 当期純利益 / 総資産

	X7 := 0.0
	if 負債総額 != 0 {
		X7 = 営業CF / 負債総額
	}

	var X8 float64
	if 当期純利益 < 0 && 前期純利益 < 0 {
		X8 = 1
	} else {
		X8 = 0
	}

	X9 := 0.0
	if (当期純利益 + 前期純利益) != 0 {
		X9 = (当期純利益 - 前期純利益) / (math.Abs(当期純利益) + math.Abs(前期純利益))
	}

	// --- O-score 計算 ---
	T := -1.32 -
		0.407*X1 +
		6.03*X2 -
		1.43*X3 +
		0.757*X4 -
		2.37*X5 -
		1.83*X6 +
		0.285*X7 -
		1.72*X8 -
		0.521*X9

	return T, nil
}
//SAFscoreを計算する
func SAFscore(data []map[string]string) (float64, error) {
	// 使うキー一覧
	keys := []string{
		"総資産",
		"利益剰余金合計",
		"税引前当期利益",
		"棚卸資産",
		"支払利息",
		"売上高",
		"完成品(棚卸資産)",
		"仕掛品(棚卸資産)",
		"原材料(棚卸資産)",
		//"その他(棚卸資産)",
	}
	if data[0]["棚卸資産"] == "" {
		data[0]["棚卸資産"] = "0"
	}
	if data[0]["完成品(棚卸資産)"] == "" {
		data[0]["完成品(棚卸資産)"] = "0"
	}
	if data[0]["仕掛品(棚卸資産)"] == "" {
		data[0]["仕掛品(棚卸資産)"] = "0"
	}
	if data[0]["原材料(棚卸資産)"] == "" {
		data[0]["原材料(棚卸資産)"] = "0"
	}
	/*if data[0]["その他(棚卸資産)"] == "" {
		data[0]["その他(棚卸資産)"] = "0"
	}*/
	if data[0]["支払利息"] == "" {
		data[0]["支払利息"] = "0"
	}
	if data[0]["売上高"] == "" {
		data[0]["売上高"] = "0"
	}
	// float64 の値を入れるマップ
	values := make(map[string]float64)
	// --- 当期データ data[0] ---
	for _, k := range keys {
		v := data[0][k]
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, fmt.Errorf("%s の数値変換に失敗（当期）: %v", k, err)
		}
		values[k] = f
	}
	// --- 値を取り出す ---
	総資産 := values["総資産"]
	利益剰余金合計 := values["利益剰余金合計"]
	税引前当期利益 := values["税引前当期利益"]
	棚卸資産 := values["棚卸資産"]
	支払利息 := values["支払利息"]
	売上高 := values["売上高"]
	完成品 := values["完成品(棚卸資産)"]
	仕掛品 := values["仕掛品(棚卸資産)"]
	原材料 := values["原材料(棚卸資産)"]
	//その他 := values["その他(棚卸資産)"]
	if 総資産 == 0 || 売上高 == 0 {
		return 0, fmt.Errorf("総資産、売上高のいずれかが 0 です")
	}
	if 棚卸資産 == 0 {
		棚卸資産 = 完成品 + 仕掛品 + 原材料 //+ その他
	}
	// --- SAF score 計算 ---
	X1 := 利益剰余金合計 / 総資産 * 100
	X2 := 税引前当期利益 / 総資産 * 100
	X3 := 棚卸資産 * 12 / 売上高
	X4 := 支払利息 / 売上高 * 100
	SAF := 0.01036*X1 + 0.02682*X2 + 0.06610*X3 + 0.02368*X4 + 0.70773
	return SAF, nil
}
