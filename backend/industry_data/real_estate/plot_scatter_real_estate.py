import pandas as pd
import matplotlib.pyplot as plt
import numpy as np

# CSVファイルを読み込む
df = pd.read_csv('output_batch_real_estate.csv', encoding='utf-8')

# 数値列を数値型に変換（エラーがある場合はNaNになる）
df['Oscore'] = pd.to_numeric(df['Oscore'], errors='coerce')
df['倒産確率(O-score)(%)'] = pd.to_numeric(df['倒産確率(O-score)(%)'], errors='coerce')
df['SAFscore'] = pd.to_numeric(df['SAFscore'], errors='coerce')

# 日本語フォントの設定（macOSの場合）
plt.rcParams['font.family'] = 'Hiragino Sans'  # macOS用
# Windowsの場合は 'MS Gothic' や 'Yu Gothic' を使用
# Linuxの場合は 'Noto Sans CJK JP' などを使用

# ===== O-scoreモデルのヒストグラム =====
oscore_data = df.dropna(subset=['Oscore', '倒産確率(O-score)(%)'])

if len(oscore_data) > 0:
    fig, (ax1, ax2) = plt.subplots(1, 2, figsize=(14, 6))
    
    # Oscoreのヒストグラム
    # 危険ライン: O-score > -1.78 が危険域（一般的な閾値）
    danger_threshold_oscore = -1.78
    ax1.hist(oscore_data['Oscore'], bins=30, color='skyblue', edgecolor='black', alpha=0.7)
    ax1.axvline(x=danger_threshold_oscore, color='red', linestyle='--', linewidth=2, label=f'危険ライン (O-score > {danger_threshold_oscore})')
    ax1.set_xlabel('Oscore', fontsize=12)
    ax1.set_ylabel('企業数', fontsize=12)
    ax1.set_title('Oscore ヒストグラム', fontsize=12, fontweight='bold')
    ax1.grid(True, alpha=0.3, axis='y')
    ax1.legend()
    
    # 危険域の企業数を計算
    danger_count_oscore = len(oscore_data[oscore_data['Oscore'] > danger_threshold_oscore])
    ax1.text(0.05, 0.95, f'危険域: {danger_count_oscore}社', 
             transform=ax1.transAxes, fontsize=10, verticalalignment='top',
             bbox=dict(boxstyle='round', facecolor='yellow', alpha=0.5))
    
    # 倒産確率のヒストグラム
    # 危険ライン: 倒産確率 > 5% が危険域
    danger_threshold_prob = 5.0
    ax2.hist(oscore_data['倒産確率(O-score)(%)'], bins=30, color='lightgreen', edgecolor='black', alpha=0.7)
    ax2.axvline(x=danger_threshold_prob, color='red', linestyle='--', linewidth=2, label=f'危険ライン (倒産確率 > {danger_threshold_prob}%)')
    ax2.set_xlabel('倒産確率(O-score)(%)', fontsize=12)
    ax2.set_ylabel('企業数', fontsize=12)
    ax2.set_title('倒産確率 ヒストグラム', fontsize=12, fontweight='bold')
    ax2.grid(True, alpha=0.3, axis='y')
    ax2.legend()
    
    # 危険域の企業数を計算
    danger_count_prob = len(oscore_data[oscore_data['倒産確率(O-score)(%)'] > danger_threshold_prob])
    ax2.text(0.05, 0.95, f'危険域: {danger_count_prob}社', 
             transform=ax2.transAxes, fontsize=10, verticalalignment='top',
             bbox=dict(boxstyle='round', facecolor='yellow', alpha=0.5))
    
    plt.suptitle('O-scoreモデル ヒストグラム（不動産業界）', fontsize=14, fontweight='bold')
    plt.tight_layout()
    plt.savefig('histogram_oscore_real_estate.png', dpi=300, bbox_inches='tight')
    print(f'O-scoreヒストグラムを保存しました: histogram_oscore_real_estate.png')
    print(f'O-score有効データポイント数: {len(oscore_data)}')
    print(f'危険域企業数 (O-score > {danger_threshold_oscore}): {danger_count_oscore}社')
    print(f'危険域企業数 (倒産確率 > {danger_threshold_prob}%): {danger_count_prob}社')
    plt.close()
    
    print('\n=== O-score統計情報 ===')
    print(f'Oscore - 平均: {oscore_data["Oscore"].mean():.4f}, 標準偏差: {oscore_data["Oscore"].std():.4f}')
    print(f'Oscore - 中央値: {oscore_data["Oscore"].median():.4f}, Q1: {oscore_data["Oscore"].quantile(0.25):.4f}, Q3: {oscore_data["Oscore"].quantile(0.75):.4f}')
    print(f'倒産確率 - 平均: {oscore_data["倒産確率(O-score)(%)"].mean():.6f}%, 標準偏差: {oscore_data["倒産確率(O-score)(%)"].std():.6f}%')
    print(f'倒産確率 - 中央値: {oscore_data["倒産確率(O-score)(%)"].median():.6f}%, Q1: {oscore_data["倒産確率(O-score)(%)"].quantile(0.25):.6f}%, Q3: {oscore_data["倒産確率(O-score)(%)"].quantile(0.75):.6f}%')

# ===== SAF-scoreモデルのヒストグラム =====
saf_data = df.dropna(subset=['SAFscore'])

if len(saf_data) > 0:
    # 危険ライン: SAFscore < 0.68 が危険域（コード内で使用されている閾値）
    danger_threshold_saf = 0.68
    
    fig, ax = plt.subplots(figsize=(10, 8))
    
    # SAFscoreのヒストグラム
    ax.hist(saf_data['SAFscore'], bins=30, color='lightcoral', edgecolor='black', alpha=0.7)
    ax.axvline(x=danger_threshold_saf, color='red', linestyle='--', linewidth=2, label=f'危険ライン (SAFscore < {danger_threshold_saf})')
    ax.set_xlabel('SAFscore', fontsize=12)
    ax.set_ylabel('企業数', fontsize=12)
    ax.set_title('SAF-scoreモデル ヒストグラム（不動産業界）', fontsize=14, fontweight='bold')
    ax.grid(True, alpha=0.3, axis='y')
    ax.legend()
    
    # 危険域の企業数を計算
    danger_count_saf = len(saf_data[saf_data['SAFscore'] < danger_threshold_saf])
    ax.text(0.05, 0.95, f'危険域: {danger_count_saf}社', 
            transform=ax.transAxes, fontsize=10, verticalalignment='top',
            bbox=dict(boxstyle='round', facecolor='yellow', alpha=0.5))
    
    plt.tight_layout()
    plt.savefig('histogram_saf_real_estate.png', dpi=300, bbox_inches='tight')
    print(f'\nSAF-scoreヒストグラムを保存しました: histogram_saf_real_estate.png')
    print(f'SAF-score有効データポイント数: {len(saf_data)}')
    print(f'危険域企業数 (SAFscore < {danger_threshold_saf}): {danger_count_saf}社')
    plt.close()
    
    print('\n=== SAF-score統計情報 ===')
    print(f'SAFscore - 平均: {saf_data["SAFscore"].mean():.4f}, 標準偏差: {saf_data["SAFscore"].std():.4f}')
    print(f'SAFscore - 中央値: {saf_data["SAFscore"].median():.4f}, Q1: {saf_data["SAFscore"].quantile(0.25):.4f}, Q3: {saf_data["SAFscore"].quantile(0.75):.4f}')
    high_risk = len(saf_data[saf_data['倒産判定(SAF)'] == '高'])
    low_risk = len(saf_data[saf_data['倒産判定(SAF)'] == '低'])
    print(f'倒産判定: 高={high_risk}社, 低={low_risk}社')


