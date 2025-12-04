# SRE講義用デモキット

SREの基本概念（SLO/SLA、エラーバジェット、可観測性、インシデントレスポンス）を
実際に手を動かしながら学べる教材パッケージです。

## 概要

このデモキットでは、シンプルなWebAPIを題材に以下を体験できます：

- **SLOの設定と監視**: 可用性99%、P95レイテンシ300ms以下
- **エラーバジェットの消費**: 障害がバジェットを食っていく様子を可視化
- **カオスエンジニアリング**: 意図的にサービスを壊して学ぶ
- **ダッシュボードでの監視**: Grafanaでリアルタイムにメトリクスを確認

## 必要なもの

- Docker & Docker Compose
- curl（動作確認用）

## クイックスタート

```bash
# 1. 全サービスを起動
docker-compose up -d

# 2. 起動確認
curl http://localhost:8100/healthz
# => ok

# 3. フロントエンドを開く
open http://localhost:8000

# 4. Grafanaを開く（詳細なメトリクス確認用）
open http://localhost:3002
# ログイン: admin / admin
# "SRE Demo Dashboard" を開く

# 5. 負荷生成を開始（オプション）
docker-compose --profile loadgen up -d
```

## アクセス先

| サービス | URL | 用途 |
|---------|-----|------|
| **Frontend** | http://localhost:8000 | デモUI（カオス操作・リアルタイム監視） |
| API | http://localhost:8100 | デモ用API |
| Grafana | http://localhost:3002 | ダッシュボード（admin/admin） |
| Prometheus | http://localhost:9090 | メトリクス確認 |
| Jaeger | http://localhost:16686 | トレース確認 |

## APIエンドポイント

| エンドポイント | 説明 |
|--------------|------|
| `GET /healthz` | ヘルスチェック |
| `GET /items` | アイテム取得（通常レスポンス） |
| `GET /items?slow=1` | 遅延レスポンス（500ms） |
| `GET /items?error=1` | エラーレスポンス（500） |
| `GET /metrics` | Prometheusメトリクス |
| `GET /chaos` | 現在のカオス設定を表示 |
| `POST /chaos?error_rate=N` | エラー率をN%に設定 |
| `POST /chaos?latency_ms=N` | N msのレイテンシを注入 |
| `POST /chaos?cpu_burn=1` | CPU負荷を有効化 |
| `POST /chaos/reset` | カオス設定をリセット |

## カオスエンジニアリング（壊し方）

`chaos/` ディレクトリに各種スクリプトを用意しています。

```bash
# レイテンシを注入（500ms）
./chaos/latency.sh 500

# エラー率を30%に
./chaos/error.sh 30

# CPU負荷を有効化
./chaos/cpu.sh 1

# APIコンテナを強制停止
./chaos/kill.sh

# 全設定をリセット
./chaos/reset.sh

# 現在の設定を確認
./chaos/status.sh

# フルデモシナリオ（段階的に壊す）
./chaos/demo-scenario.sh
```

## 講義での使い方

### 推奨フロー

1. **導入** (5分)
   - SREとは何か、なぜ必要か
   - [slides/lecture.md](slides/lecture.md) の最初の部分

2. **SLOの説明** (10分)
   - SLI/SLO/SLAの違い
   - 今日のデモで使うSLO: 可用性99%、P95レイテンシ300ms

3. **環境起動** (5分)
   - `docker-compose up -d`
   - Grafanaダッシュボードを開く

4. **正常状態の確認** (5分)
   - 緑のダッシュボードを見せる
   - メトリクスの意味を説明

5. **カオス実験** (15分)
   - `./chaos/demo-scenario.sh` を実行
   - または手動で段階的に壊す
   - エラーバジェットが減っていく様子を観察

6. **インシデントレスポンス** (10分)
   - 障害検知 → 調査 → 復旧の流れ
   - `./chaos/reset.sh` で復旧

7. **まとめ** (5分)
   - SREの本質
   - 次のステップ

### 講義スライド

[slides/lecture.md](slides/lecture.md) にMarkdown形式のスライドがあります。
お好みのプレゼンテーションツールで表示してください。

## SLO設定

このデモで使用しているSLO：

| 指標 | 目標 | エラーバジェット |
|-----|------|----------------|
| 可用性 | 99% | 1%のリクエスト失敗を許容 |
| レイテンシ | P95 < 300ms | 5%のリクエストは300ms超を許容 |

## ファイル構成

```
sre-demo/
├── README.md                 # このファイル
├── docker-compose.yml        # 全サービス起動設定
├── frontend/
│   ├── index.html           # デモUI（カオス操作・監視）
│   └── Dockerfile
├── app/
│   ├── main.go              # デモAPI（Go）
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── observability/
│   ├── prometheus.yml       # Prometheus設定
│   └── grafana/
│       ├── dashboards/
│       │   └── sre-demo.json    # SREダッシュボード
│       └── provisioning/
│           ├── dashboards/
│           │   └── dashboards.yml
│           └── datasources/
│               └── datasources.yml
├── chaos/
│   ├── latency.sh           # レイテンシ注入
│   ├── error.sh             # エラー注入
│   ├── cpu.sh               # CPU負荷
│   ├── kill.sh              # コンテナ停止
│   ├── reset.sh             # リセット
│   ├── status.sh            # 状態確認
│   └── demo-scenario.sh     # フルデモシナリオ
└── slides/
    └── lecture.md           # 講義スライド
```

## トラブルシューティング

### Grafanaにダッシュボードが表示されない

```bash
# サービス再起動
docker-compose down
docker-compose up -d
```

### メトリクスが取れない

```bash
# Prometheusのターゲット状態を確認
open http://localhost:9090/targets
```

### APIが応答しない

```bash
# コンテナの状態確認
docker-compose ps

# ログ確認
docker-compose logs api
```

## クリーンアップ

```bash
# 全サービス停止・削除
docker-compose down

# ボリュームも含めて完全削除
docker-compose down -v
```

## ライセンス

このデモキットは教育目的で自由に使用できます。
