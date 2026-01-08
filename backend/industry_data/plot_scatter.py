import pandas as pd
import matplotlib.pyplot as plt
import numpy as np
import sys
import os

def plot_scatter(industry_name, csv_filename=None):
    """
    業界データの散布図を生成する汎用関数
    
    Args:
        industry_name: 業界名（例: 'real_estate', 'retail'）
        csv_filename: CSVファイル名（省略時は output_batch_{industry_name}.csv）
    """
    # スクリプトのディレクトリを取得
    script_dir = os.path.dirname(os.path.abspath(__file__))
    industry_dir = os.path.join(script_dir, industry_name)
    
    # CSVファイル名を決定
    if csv_filename is None:
        csv_filename = f'output_batch_{industry_name}.csv'
    
    csv_path = os.path.join(industry_dir, csv_filename)
    
    # ファイルの存在確認
    if not os.path.exists(csv_path):
        print(f'エラー: CSVファイルが見つかりません: {csv_path}')
        return
    
    # CSVファイルを読み込む
    df = pd.read_csv(csv_path, encoding='utf-8')
    
    # 数値列を数値型に変換（エラーがある場合はNaNになる）
    df['Oscore'] = pd.to_numeric(df['Oscore'], errors='coerce')
    df['倒産確率(O-score)(%)'] = pd.to_numeric(df['倒産確率(O-score)(%)'], errors='coerce')
    df['SAFscore'] = pd.to_numeric(df['SAFscore'], errors='coerce')
    
    # 日本語フォントの設定（macOSの場合）
    plt.rcParams['font.family'] = 'Hiragino Sans'  # macOS用
    # Windowsの場合は 'MS Gothic' や 'Yu Gothic' を使用
    # Linuxの場合は 'Noto Sans CJK JP' などを使用
    
    # 業界名を日本語に変換（必要に応じて拡張）
    industry_jp = {
        'real_estate': '不動産業界',
        'textile': '繊維業界',
        'retail': '小売業界',
        'manufacturing': '製造業界'
    }.get(industry_name, industry_name)
    
    # ===== O-scoreモデルの散布図 =====
    oscore_data = df.dropna(subset=['Oscore', '倒産確率(O-score)(%)'])
    
    if len(oscore_data) > 0:
        plt.figure(figsize=(12, 8))
        plt.scatter(oscore_data['Oscore'], oscore_data['倒産確率(O-score)(%)'], 
                    alpha=0.6, s=100, edgecolors='black', linewidth=0.5, c='blue')
        plt.xlabel('Oscore', fontsize=12)
        plt.ylabel('倒産確率(O-score)(%)', fontsize=12)
        plt.title(f'O-scoreモデル 散布図（{industry_jp}）', fontsize=14, fontweight='bold')
        plt.grid(True, alpha=0.3)
        plt.tight_layout()
        output_filename = f'scatter_plot_oscore_{industry_name}.png'
        output_path = os.path.join(industry_dir, output_filename)
        plt.savefig(output_path, dpi=300, bbox_inches='tight')
        print(f'O-score散布図を保存しました: {output_path}')
        print(f'O-score有効データポイント数: {len(oscore_data)}')
        plt.close()
        
        print('\n=== O-score統計情報 ===')
        print(f'Oscore - 平均: {oscore_data["Oscore"].mean():.4f}, 標準偏差: {oscore_data["Oscore"].std():.4f}')
        print(f'倒産確率 - 平均: {oscore_data["倒産確率(O-score)(%)"].mean():.6f}%, 標準偏差: {oscore_data["倒産確率(O-score)(%)"].std():.6f}%')
    else:
        print('O-scoreデータがありません')
    
    # ===== SAF-scoreモデルの散布図 =====
    saf_data = df.dropna(subset=['SAFscore'])
    
    if len(saf_data) > 0:
        # 倒産判定(SAF)で色分け
        colors = []
        for idx, row in saf_data.iterrows():
            if row['倒産判定(SAF)'] == '高':
                colors.append('red')
            elif row['倒産判定(SAF)'] == '低':
                colors.append('blue')
            else:
                colors.append('gray')
        
        plt.figure(figsize=(12, 8))
        plt.scatter(range(len(saf_data)), saf_data['SAFscore'], 
                    c=colors, alpha=0.6, s=100, edgecolors='black', linewidth=0.5)
        plt.xlabel('企業番号', fontsize=12)
        plt.ylabel('SAFscore', fontsize=12)
        plt.title(f'SAF-scoreモデル 散布図（{industry_jp}）', fontsize=14, fontweight='bold')
        plt.grid(True, alpha=0.3)
        
        # 凡例を追加
        from matplotlib.patches import Patch
        legend_elements = [
            Patch(facecolor='blue', label='倒産判定: 低'),
            Patch(facecolor='red', label='倒産判定: 高'),
            Patch(facecolor='gray', label='倒産判定: 不明')
        ]
        plt.legend(handles=legend_elements, loc='upper right')
        
        plt.tight_layout()
        output_filename = f'scatter_plot_saf_{industry_name}.png'
        output_path = os.path.join(industry_dir, output_filename)
        plt.savefig(output_path, dpi=300, bbox_inches='tight')
        print(f'\nSAF-score散布図を保存しました: {output_path}')
        print(f'SAF-score有効データポイント数: {len(saf_data)}')
        plt.close()
        
        print('\n=== SAF-score統計情報 ===')
        print(f'SAFscore - 平均: {saf_data["SAFscore"].mean():.4f}, 標準偏差: {saf_data["SAFscore"].std():.4f}')
        high_risk = len(saf_data[saf_data['倒産判定(SAF)'] == '高'])
        low_risk = len(saf_data[saf_data['倒産判定(SAF)'] == '低'])
        print(f'倒産判定: 高={high_risk}社, 低={low_risk}社')
    else:
        print('SAF-scoreデータがありません')

if __name__ == '__main__':
    if len(sys.argv) < 2:
        print('使用方法: python plot_scatter.py <業界名> [CSVファイル名]')
        print('例: python plot_scatter.py real_estate')
        print('例: python plot_scatter.py retail output_batch_retail.csv')
        sys.exit(1)
    
    industry_name = sys.argv[1]
    csv_filename = sys.argv[2] if len(sys.argv) > 2 else None
    plot_scatter(industry_name, csv_filename)

