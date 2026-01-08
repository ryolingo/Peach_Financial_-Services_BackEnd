package handler

import (
    "encoding/csv"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "financial-app/edinet_api"
    "math"
)

// 不動産業界の主要企業リスト（検索用文字列リスト）
var RealEstateCompanyNames = []string{
    // --- 大手デベロッパー ---
    "三井不動産", "三菱地所", "住友不動産", "東急不動産ホールディングス", "野村不動産ホールディングス", "東京建物", "ヒューリック",
    "ダイビル", "日鉄興和不動産", "森トラスト", "平和不動産",

    // --- ハウスメーカー・戸建て ---
    "飯田グループホールディングス", "オープンハウスグループ", "ＭＩＲＡＲＴＨホールディングス", "ケイアイスター不動産",
    "スターツコーポレーション", "フジ住宅", "グランディハウス", "ファースト住建", "明和地所", "ゴールドクレスト",
    "エスリード", "日神グループホールディングス", "ＬＡホールディングス", "カチタス", "ＡＶＡＮＴＩＡ",
    "三栄建築設計", "タマホーム", "サン欧ホーム", "日本ハウスホールディングス", "ウッドフレンズ", "ラ・アトレ",

    // --- マンション・投資・管理 ---
    "大東建託", "レオパレス２１", "プレサンスコーポレーション", "トーセイ", "日本エスコン",
    "サンフロンティア不動産", "サムティホールディングス", "フージャースホールディングス", "Ａｎｄ　Ｄｏホールディングス",
    "ジェイ・エス・ビー", "ＧＡ　ｔｅｃｈｎｏｌｏｇｉｅｓ", "霞ヶ関キャピタル", "コスモスイニシア", "リログループ",
    "イオンモール", "空港施設", "アールエイジ", "グッドコムアセット",
    "インテリックス", "アスコット", "プロパティエージェント", "ムゲンエステート",
    "ビーロット", "ファーストブラザーズ", "シーアールイー", "ランドビジネス", "コーセーアールイー",
    "ランド", "エムジーホーム", "ディア・ライフ", "フィージャース", "スター・マイカ・ホールディングス",
    "ＡＤワークスグループ", "プロパスト", "イントランス", "セントラル総合開発", "アーバネットコーポレーション",
    "フィル・カンパニー", "マリオン", "香陵住販", "リベレステ", "ＡＰＡＭＡＮ", "地主",
    "東京楽天地", "エフ・ジェー・ネクストホールディングス", "ライブズ", "ＪＰＭＣ", "ＳＲＥホールディングス",
    "ＴＨＥグローバル社", "三重交通グループホールディングス", "ノバック", "プライムストラテジー", "ヨシコン",
    "野村不動産マスターファンド", "アグレ都市デザイン", "ＴＯＫＹＯ　ＢＡＳＥ", "フェイスネットワーク",
    "サンセイランディック", "グローバル・リンク・マネジメント", "毎日コムネット", "京阪神ビルディング",
    "ホームポジション", "日住サービス", "Ｇ－ＦＡＣＴＯＲＹ", "アズ企画設計", "片倉工業", "ランディックス",

    // --- 不動産再生・テック・その他 ---
    "いちご", "ハウスコム", "イーグランド", "ウェルス・マネジメント", "テンポイノベーション",
    "クリアル", "ランドネット", "リベロ", "LeTech", "ファーストコーポレーション",
    "エストラスト", "日本グランデ", "和田興産", "原弘産", "REVOLUTION",
}

// 繊維業界の主要企業リスト（検索用文字列リスト）
var TextileCompanyNames = []string{
    // --- 大手・素材メーカー ---
    "東レ", "帝人", "東洋紡", "ユニチカ", "富士紡ホールディングス", "日清紡ホールディングス", "クラボウ",
    "ダイワボウホールディングス", "シキボウ", "日東紡績", "片倉工業", "グンゼ", "神栄",
    
    // --- 素材・加工 ---
    "住江織物", "日本フエルト", "日本バイリーン", "エコナックホールディングス", "日東製網", "アツギ",
    "イチカワ", "ダイニック", "共和レザー", "セーレン", "ソトー", "東海染工", "小松マテーレ",
    "オーベクス", "ワコールホールディングス", "ホギメディカル",
    
    // --- アウトドア・スポーツ ---
    "ゴールドウイン", "デサント",
    
    // --- アパレル・ファッション・小売 ---
    "オンワードホールディングス", "三陽商会", "ＴＳＩホールディングス", "ワールド", "しまむら",
    "ファーストリテイリング", "アダストリア", "ユナイテッドアローズ", "良品計画",
    "セブン＆アイ・ホールディングス", "コメリ", "Ｊフロントリテイリング", "高島屋",
    "ライトオン", "マックハウス", "コメダホールディングス", "アレンザホールディングス",
    "バロックジャパンリミテッド", "スタジオアリス", "ロコンド", "力の源ホールディングス",
    "Ｎｏ．１", "ＦＯＯＤ　＆　ＬＩＦＥ", "アセンテック", "パルグループホールディングス",
    "サックスバー", "サマンサタバサジャパン", "ＤＣＭホールディングス", "コーナン商事",
    "スクロール", "タカキュー", "ＡＯＫＩホールディングス", "はるやまホールディングス",
    "青山商事", "夢展望", "ＺＯＺＯ", "アマナ", "フジックス",
    
    // --- その他 ---
    "日本毛織", "ダイトウボウ", "トーア紡コーポレーション", "ダイドーリミテッド",
    "ヨシックスホールディングス", "ユナイテッド・スーパーマーケット", "エス・エル・エム",
    "フジコー", "芦森工業", "アクサス", "昭栄薬品", "ウイルプラスホールディングス",
    "ＪＭホールディングス", "歯愛メディカル", "農業総合研究所", "ベガコーポレーション",
    "サツドラホールディングス", "デファクトスタンダード", "串カツ田中ホールディングス",
    "クスリのアオキ", "アルペン", "ハブ", "ラクーンホールディングス", "プラザクリエイト",
    "高速", "扶桑電通", "アイエーグループ", "イオン北海道", "コジマ", "ヒマラヤ",
    "マルヨシセンター", "エコス", "ワタミ", "マルシェ", "パン・パシフィック", "丸文",
    "西松屋チェーン", "ゼンショーホールディングス", "ハピネット", "幸楽苑ホールディングス",
    "ワークマン",
}

// GetFinancialData : 単一企業検索用（main.goのエラーを解消するために復活）
func GetFinancialData(w http.ResponseWriter, r *http.Request) {
    log.Println("APIリクエスト: /api/financial_data")

    startDate := r.URL.Query().Get("start_date")
    if startDate == "" {
        http.Error(w, "start_dateが必要です", http.StatusBadRequest)
        return
    }
    endDate := r.URL.Query().Get("end_date")
    if endDate == "" {
        endDate = startDate
    }
    companyName := r.URL.Query().Get("company_name")
    if companyName == "" {
        http.Error(w, "company_nameが必要です", http.StatusBadRequest)
        return
    }

    // 書類一覧取得
    docs, err := edinet_api.GetDocuments(startDate, endDate)
    if err != nil {
        http.Error(w, "APIエラー", http.StatusInternalServerError)
        return
    }

    // 会社名検索
    docIDs, err := edinet_api.CompanydocIDs(docs, companyName)
    if err != nil || len(docIDs) == 0 {
        http.Error(w, "該当企業が見つかりません", http.StatusNotFound)
        return
    }

    // 最新の1件を取得
    docID := docIDs[0]
    zipFiles, _ := edinet_api.GetDocumentFile([]string{docID})
    edinet_api.Meltzip(zipFiles)
    results, _ := edinet_api.GetXBRLContent([]string{docID})
    
    // 計算
    oscore, _ := edinet_api.Oscore(results)
    safscore, _ := edinet_api.SAFscore(results)
    
    // JSON返却
    resp := map[string]interface{}{
        "company": companyName,
        "oscore": oscore,
        "safscore": safscore,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

// GetFinancialDataBatch : 100社一括処理用
func GetFinancialDataBatch(w http.ResponseWriter, r *http.Request) {
    log.Println("APIリクエスト: /api/financial_data_batch (List Match Mode)")

    // 1. 期間取得
    startDate := r.URL.Query().Get("start_date")
    endDate := r.URL.Query().Get("end_date")
    if startDate == "" {
        http.Error(w, "start_dateが必要です", http.StatusBadRequest)
        return
    }
    if endDate == "" {
        endDate = startDate
    }

    // 2. EDINET　 APIから書類リストを取得
    docs, err := edinet_api.GetDocuments(startDate, endDate)
    if err != nil {
        log.Printf("EDINET APIエラー: %v", err)
        http.Error(w, "メタデータの取得に失敗しました", http.StatusInternalServerError)
        return
    }
    log.Printf("★取得した全書類数: %d件 (期間: %s ~ %s)", len(docs), startDate, endDate)
    
    if len(docs) < 50 {
         log.Println("⚠️ 警告: 書類数が少なすぎます。平日(6/27, 6/28等)を指定してください。")
    }

    // 3. 既存のCSVファイルから処理済み会社名を読み込む
    csvFileName := "output_batch.csv"
    existingCompanies := make(map[string]bool)
    
    if _, err := os.Stat(csvFileName); err == nil {
        // CSVファイルが存在する場合は読み込む
        csvFile, err := os.Open(csvFileName)
        if err == nil {
            reader := csv.NewReader(csvFile)
            records, err := reader.ReadAll()
            if err == nil && len(records) > 1 {
                // ヘッダー行をスキップして、会社名（1列目）を取得
                for i := 1; i < len(records); i++ {
                    if len(records[i]) > 0 {
                        companyName := records[i][0]
                        existingCompanies[companyName] = true
                    }
                }
                log.Printf("既存のCSVから %d 社の処理済みデータを読み込みました", len(existingCompanies))
            }
            csvFile.Close()
        }
    }

    // 4. CSVファイルを開く（追記モード）
    var file *os.File
    if _, err := os.Stat(csvFileName); err == nil {
        // 既存ファイルを追記モードで開く
        file, err = os.OpenFile(csvFileName, os.O_APPEND|os.O_WRONLY, 0644)
        if err != nil {
            http.Error(w, "CSVファイルのオープンに失敗しました", http.StatusInternalServerError)
            return
        }
    } else {
        // ファイルが存在しない場合は新規作成
        file, err = os.Create(csvFileName)
        if err != nil {
            http.Error(w, "CSV作成失敗", http.StatusInternalServerError)
            return
        }
        header := "会社名,証券コード,Oscore,倒産確率(O-score)(%),SAFscore,倒産判定(SAF),エラー\n"
        file.WriteString(header)
    }
    defer file.Close()

    倒産判別点 := 0.68
    successCount := 0
    errorCount := 0
    var processedCompanies []string

    log.Println("--- 名前マッチング処理開始 ---")
    totalTargets := len(RealEstateCompanyNames)

    // 5. 会社名リストを走査してAPI結果から探す
    for i, targetName := range RealEstateCompanyNames {
        fmt.Printf("🔍 [%d/%d] 検索中: %s ... ", i+1, totalTargets, targetName)
        
        // 既にCSVに存在する会社はスキップ
        if existingCompanies[targetName] {
            fmt.Println("⏭️ 既に処理済み（スキップ）")
            continue
        }

        docIDs, err := edinet_api.CompanydocIDs(docs, targetName)
        
        if err != nil || len(docIDs) == 0 {
            fmt.Println("❌ 見つかりません")
            errorCount++
            continue
        }

        // ヒットした場合（最新の1件だけ処理）
        docID := docIDs[0]
        fmt.Printf("✅ ヒット! (docID: %s)\n", docID)
        processedCompanies = append(processedCompanies, targetName)

        // (3) ZIP取得〜計算
        zipFiles, err := edinet_api.GetDocumentFile([]string{docID})
        if err != nil {
            log.Printf("❌ %s: ZIP取得失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,ZIP取得失敗\n", targetName))
            errorCount++
            continue
        }

        err = edinet_api.Meltzip(zipFiles)
        if err != nil {
            log.Printf("❌ %s: ZIP解凍失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,ZIP解凍失敗\n", targetName))
            errorCount++
            continue
        }

        results, err := edinet_api.GetXBRLContent([]string{docID})
        if err != nil {
            log.Printf("❌ %s: XBRL抽出失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,XBRL抽出失敗\n", targetName))
            errorCount++
            continue
        }

        oscore, err := edinet_api.Oscore(results)
        if err != nil {
            log.Printf("❌ %s: O-score計算失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,O-score計算不可(%v)\n", targetName, err))
            errorCount++
            continue
        }

        safscore, err := edinet_api.SAFscore(results)
        safErrStr := ""
        if err != nil {
            safErrStr = fmt.Sprintf("SAF失敗: %v", err)
            log.Printf("⚠️ %s: SAF計算失敗: %v", targetName, err)
        }

        倒産確率 := (1/(1+math.Exp(-oscore))) * 100
        倒産判定SAF := "低"
        if err == nil && safscore < 倒産判別点 {
            倒産判定SAF = "高"
        } else if err != nil {
            倒産判定SAF = "-"
        }
        
        // 証券コードはXBRL結果から取得（あれば）
        secCode := ""
        if len(results) > 0 {
            secCode = results[0]["証券コード"]
        }

        // CSV書き込み
        dataRow := fmt.Sprintf("%s,%s,%.4f,%.9f,%.4f,%s,%s\n", 
            targetName, secCode, oscore, 倒産確率, safscore, 倒産判定SAF, safErrStr)
        file.WriteString(dataRow)
        successCount++
    }

    // 6. 結果返却
    result := map[string]interface{}{
        "processed_companies": processedCompanies,
        "success_count":       successCount,
        "error_count":         errorCount,
        "csv_file":            csvFileName,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
    
    log.Printf("✅ 処理完了: ヒット=%d件, 成功=%d件", len(processedCompanies), successCount)
}

// GetFinancialDataBatchTextile : 繊維業界一括処理用
func GetFinancialDataBatchTextile(w http.ResponseWriter, r *http.Request) {
    log.Println("APIリクエスト: /api/financial_data_batch_textile (Textile Industry)")

    // 1. 期間取得
    startDate := r.URL.Query().Get("start_date")
    endDate := r.URL.Query().Get("end_date")
    if startDate == "" {
        http.Error(w, "start_dateが必要です", http.StatusBadRequest)
        return
    }
    if endDate == "" {
        endDate = startDate
    }

    // 2. EDINET APIから書類リストを取得
    docs, err := edinet_api.GetDocuments(startDate, endDate)
    if err != nil {
        log.Printf("EDINET APIエラー: %v", err)
        http.Error(w, "メタデータの取得に失敗しました", http.StatusInternalServerError)
        return
    }
    log.Printf("★取得した全書類数: %d件 (期間: %s ~ %s)", len(docs), startDate, endDate)
    
    if len(docs) < 50 {
         log.Println("⚠️ 警告: 書類数が少なすぎます。平日(6/27, 6/28等)を指定してください。")
    }

    // 3. 既存のCSVファイルから処理済み会社名を読み込む
    csvFileName := "industry_data/textile/output_batch_textile.csv"
    existingCompanies := make(map[string]bool)
    
    // ディレクトリが存在しない場合は作成
    if err := os.MkdirAll("industry_data/textile", 0755); err != nil {
        log.Printf("ディレクトリ作成エラー: %v", err)
    }
    
    if _, err := os.Stat(csvFileName); err == nil {
        // CSVファイルが存在する場合は読み込む
        csvFile, err := os.Open(csvFileName)
        if err == nil {
            reader := csv.NewReader(csvFile)
            records, err := reader.ReadAll()
            if err == nil && len(records) > 1 {
                // ヘッダー行をスキップして、会社名（1列目）を取得
                for i := 1; i < len(records); i++ {
                    if len(records[i]) > 0 {
                        companyName := records[i][0]
                        existingCompanies[companyName] = true
                    }
                }
                log.Printf("既存のCSVから %d 社の処理済みデータを読み込みました", len(existingCompanies))
            }
            csvFile.Close()
        }
    }

    // 4. CSVファイルを開く（追記モード）
    var file *os.File
    if _, err := os.Stat(csvFileName); err == nil {
        // 既存ファイルを追記モードで開く
        file, err = os.OpenFile(csvFileName, os.O_APPEND|os.O_WRONLY, 0644)
        if err != nil {
            http.Error(w, "CSVファイルのオープンに失敗しました", http.StatusInternalServerError)
            return
        }
    } else {
        // ファイルが存在しない場合は新規作成
        file, err = os.Create(csvFileName)
        if err != nil {
            http.Error(w, "CSV作成失敗", http.StatusInternalServerError)
            return
        }
        header := "会社名,証券コード,Oscore,倒産確率(O-score)(%),SAFscore,倒産判定(SAF),エラー\n"
        file.WriteString(header)
    }
    defer file.Close()

    倒産判別点 := 0.68
    successCount := 0
    errorCount := 0
    var processedCompanies []string

    log.Println("--- 繊維業界 名前マッチング処理開始 ---")
    totalTargets := len(TextileCompanyNames)

    // 5. 会社名リストを走査してAPI結果から探す
    for i, targetName := range TextileCompanyNames {
        fmt.Printf("🔍 [%d/%d] 検索中: %s ... ", i+1, totalTargets, targetName)
        
        // 既にCSVに存在する会社はスキップ
        if existingCompanies[targetName] {
            fmt.Println("⏭️ 既に処理済み（スキップ）")
            continue
        }

        docIDs, err := edinet_api.CompanydocIDs(docs, targetName)
        
        if err != nil || len(docIDs) == 0 {
            fmt.Println("❌ 見つかりません")
            errorCount++
            continue
        }

        // ヒットした場合（最新の1件だけ処理）
        docID := docIDs[0]
        fmt.Printf("✅ ヒット! (docID: %s)\n", docID)
        processedCompanies = append(processedCompanies, targetName)

        // (3) ZIP取得〜計算
        zipFiles, err := edinet_api.GetDocumentFile([]string{docID})
        if err != nil {
            log.Printf("❌ %s: ZIP取得失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,ZIP取得失敗\n", targetName))
            errorCount++
            continue
        }

        err = edinet_api.Meltzip(zipFiles)
        if err != nil {
            log.Printf("❌ %s: ZIP解凍失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,ZIP解凍失敗\n", targetName))
            errorCount++
            continue
        }

        results, err := edinet_api.GetXBRLContent([]string{docID})
        if err != nil {
            log.Printf("❌ %s: XBRL抽出失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,XBRL抽出失敗\n", targetName))
            errorCount++
            continue
        }

        oscore, err := edinet_api.Oscore(results)
        if err != nil {
            log.Printf("❌ %s: O-score計算失敗: %v", targetName, err)
            file.WriteString(fmt.Sprintf("%s,,,,,,O-score計算不可(%v)\n", targetName, err))
            errorCount++
            continue
        }

        safscore, err := edinet_api.SAFscore(results)
        safErrStr := ""
        if err != nil {
            safErrStr = fmt.Sprintf("SAF失敗: %v", err)
            log.Printf("⚠️ %s: SAF計算失敗: %v", targetName, err)
        }

        倒産確率 := (1/(1+math.Exp(-oscore))) * 100
        倒産判定SAF := "低"
        if err == nil && safscore < 倒産判別点 {
            倒産判定SAF = "高"
        } else if err != nil {
            倒産判定SAF = "-"
        }
        
        // 証券コードはXBRL結果から取得（あれば）
        secCode := ""
        if len(results) > 0 {
            secCode = results[0]["証券コード"]
        }

        // CSV書き込み
        dataRow := fmt.Sprintf("%s,%s,%.4f,%.9f,%.4f,%s,%s\n", 
            targetName, secCode, oscore, 倒産確率, safscore, 倒産判定SAF, safErrStr)
        file.WriteString(dataRow)
        successCount++
    }

    // 6. 結果返却
    result := map[string]interface{}{
        "processed_companies": processedCompanies,
        "success_count":       successCount,
        "error_count":         errorCount,
        "csv_file":            csvFileName,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
    
    log.Printf("✅ 処理完了: ヒット=%d件, 成功=%d件", len(processedCompanies), successCount)
}