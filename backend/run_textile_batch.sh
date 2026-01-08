#!/bin/bash

# 繊維業界のバッチ処理を実行するスクリプト
# 使用方法: ./run_textile_batch.sh <start_date> [end_date]
# 例: ./run_textile_batch.sh 2024-06-27

if [ -z "$1" ]; then
    echo "使用方法: $0 <start_date> [end_date]"
    echo "例: $0 2024-06-27"
    exit 1
fi

START_DATE=$1
END_DATE=${2:-$START_DATE}

echo "=========================================="
echo "繊維業界バッチ処理を開始します"
echo "期間: $START_DATE ～ $END_DATE"
echo "=========================================="

# APIを呼び出してデータを取得
curl -X GET "http://localhost:8080/api/financial_data_batch_textile?start_date=${START_DATE}&end_date=${END_DATE}" \
    -H "Content-Type: application/json" | jq '.'

echo ""
echo "=========================================="
echo "処理が完了しました"
echo "CSVファイル: industry_data/textile/output_batch_textile.csv"
echo "=========================================="
echo ""
echo "散布図を生成するには以下を実行してください:"
echo "  cd industry_data/textile"
echo "  python3 plot_scatter_textile.py"

