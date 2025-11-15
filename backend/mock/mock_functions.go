package mock

import (
	"bytes"
	"errors"
	"io"
	"time"

	"financial-app/model" // modelパッケージをインポート
)

// GetDummyDocuments はダミーのdocIDを返す
// 本来はEDINET APIを叩いて書類リストを取得する関数
func GetDummyDocuments() (string, error) {
	time.Sleep(1 * time.Second)
	// 成功したと仮定して、ダミーのIDとnil（エラーなし）を返す
	return "doc-id-12345", nil
}

// GetDummyDocumentFile はダミーのZIPファイル（の中身）を返す
// 本来は指定されたdocIDのZIPファイルをダウンロードする関数
func GetDummyDocumentFile(docID string) (io.Reader, error) {
	if docID == "" {
		return nil, errors.New("docIDが空です")
	}
	// ダミーのファイルの中身（実際はただの文字列）
	dummyZipContent := "これはダミーのZIPファイルの中身です。"
	// 文字列をio.Readerインタフェースに変換して返す
	return bytes.NewReader([]byte(dummyZipContent)), nil
}

// ExtractDummyData はダミーの財務データを返す。
// 本来はZIPファイルを解析して財務データを抽出する関数。
func ExtractDummyData(zipReader io.Reader) (*model.FinancialData, error) {
	if zipReader == nil {
		return nil, errors.New("zipReaderがnilです")
	}

	data := &model.FinancialData{
        CompanyName: "株式会社Peach Financial",
        SubmitDate:  "2025-10-21",
        Sales:       100000000,
        Profit:      5000000,
    }

	// 作成したデータを返す
	return data, nil
}