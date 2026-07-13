# ポモドーロタイマー Webアプリケーション アーキテクチャ案

## 1. 目的

本ドキュメントは、Go の net/http と HTML/CSS/JavaScript を用いて、ポモドーロタイマーの Web アプリケーションを実装するためのアーキテクチャ方針を定義する。

狙いは次の 3 点。

- UI モックを再現しやすい構成にする
- 小さく作って段階的に拡張できる構成にする
- ユニットテストを書きやすい責務分離にする

## 2. 全体方針

- フロントエンドは 1 ページ構成の軽量 SPA とする
- バックエンドは net/http のみで API と静的ファイル配信を同居させる
- タイマー状態の正本はサーバ側で保持する
- クライアントは表示と操作入力に集中し、状態更新は API 経由で行う

## 3. 推奨構成

```mermaid
flowchart LR
  U[Browser<br/>HTML/CSS/JS] -->|GET /| S[Go net/http Server]
  U -->|GET /assets/*| S
  U -->|GET/POST /api/*| S
  S --> T[Timer Engine<br/>State Machine]
  S --> R[Stats Repository]
  R --> F[(In-memory / JSON file)]
```

## 4. ディレクトリ構成案

実装は必ず pomodoro 配下に配置する。

- pomodoro/cmd/server/main.go
  - エントリポイント
  - 依存関係の組み立て
  - ルーティング設定
- pomodoro/internal/http/handlers.go
  - HTTP ハンドラ
  - リクエスト検証
  - JSON 入出力
- pomodoro/internal/timer/model.go
  - タイマー状態定義
  - コマンド定義
  - レスポンス DTO
- pomodoro/internal/timer/engine.go
  - 状態遷移ロジック
  - ドメインルール
- pomodoro/internal/timer/clock.go
  - Clock 抽象
  - 実時間実装とテスト用実装
- pomodoro/internal/stats/repository.go
  - 統計保存インターフェース
- pomodoro/internal/stats/memory_repo.go
  - メモリ実装
- pomodoro/internal/stats/file_repo.go
  - JSON ファイル実装（必要になった段階で追加）
- pomodoro/web/templates/index.html
  - 画面骨格
- pomodoro/web/static/css/app.css
  - UI スタイル
- pomodoro/web/static/js/app.js
  - 描画更新
  - API 通信
  - ユーザー操作ハンドリング

## 5. ドメインモデル

### 5.1 タイマー状態

- idle
- running
- paused
- finished

### 5.2 セッション種別

- work
- short_break
- long_break

### 5.3 主要データ

- durationSec
- remainingSec
- startedAt
- baseRemainingSec
- sessionType
- completedPomodorosToday
- focusedSecToday
- cycleIndex

### 5.4 状態更新方針

秒ごとの単純減算ではなく、開始時刻と経過時間から remainingSec を算出する。
この方式により、ドリフトを抑制でき、テストで時間経過を再現しやすくなる。

## 6. API 設計（最小セット）

- GET /api/state
  - 現在のタイマー状態を取得
- POST /api/start
  - タイマー開始または再開
- POST /api/pause
  - 一時停止
- POST /api/reset
  - 現在セッションを初期化
- POST /api/skip
  - 現在セッションを終了して次へ進む
- GET /api/stats/today
  - 当日の完了回数と集中時間を取得
- POST /api/settings
  - 作業時間や休憩時間などを更新

レスポンスは共通で currentState を返す形に統一し、フロント側の分岐を単純化する。

## 7. テスト容易性を高めるための設計ルール

### 7.1 Clock 抽象の導入

- Engine は直接現在時刻を読まない
- Clock インターフェース経由で時刻を取得する
- テストでは FakeClock で任意時刻に進める

効果:

- 25 分経過などを待たずに再現可能
- 時刻依存の不安定テストを回避

### 7.2 状態遷移の純粋化

- 可能な限り純粋関数で遷移を表現する
- 入力: 現在状態、コマンド、現在時刻
- 出力: 次状態、イベント、エラー

効果:

- テーブル駆動テストを組みやすい
- 分岐網羅がしやすい

### 7.3 永続化のポート化

- 統計保存は Repository インターフェースにのみ依存
- ユニットテストは In-memory 実装を使う
- 失敗ケースはスタブで再現する

効果:

- I/O 依存なしで高速に検証可能
- ファイル保存失敗の経路も検証可能

### 7.4 HTTP 層の薄化

- ハンドラは入力検証とレスポンス整形に限定
- ビジネスロジックは Engine に委譲

効果:

- ハンドラテストとドメインテストの責務分離が明確
- 変更時の影響範囲が小さい

### 7.5 エラー型の分類

- ドメインエラー: 不正な状態遷移
- インフラエラー: 保存失敗など

効果:

- 期待する失敗理由をテストで明確に検証できる

### 7.6 共有状態管理の一元化

- 共有状態の更新点を Engine に集約
- 排他制御は Engine 内に閉じ込める

効果:

- 競合バグの調査範囲を限定
- race 検知テストの設計が容易

## 8. フロントエンド方針

- 円形プログレスは SVG または conic-gradient で実装
- 中央に残り時間 mm:ss を表示
- ボタンは状態に応じてラベルを切り替える
- 今日の進捗カードは stats API を表示

更新方法はまず 1 秒ポーリングで開始し、必要に応じて将来的に SSE へ拡張する。

## 9. 実装順序

1. timer engine の状態遷移を実装し、単体テストを先に作成する
2. HTTP ハンドラを実装し、httptest で契約を検証する
3. HTML/CSS でモックに沿った静的 UI を再現する
4. JavaScript で API と接続して画面更新を実装する
5. 必要に応じて stats のファイル永続化を追加する

## 10. テスト戦略

推奨の比率:

- 状態遷移の単体テスト: 70%
- HTTP 契約テスト: 20%
- 軽量 E2E テスト: 10%

最低限の重要ケース:

- start から running へ遷移できる
- pause と resume が正しく動作する
- reset で初期値に戻る
- work セッション完了時に当日完了回数が加算される
- 一連のサイクルで short_break と long_break が正しく切り替わる

## 11. 将来拡張

- 通知音
- ブラウザ通知
- ユーザーごとの状態分離
- SSE または WebSocket によるプッシュ更新
- 設定の永続化強化

本アーキテクチャは、現時点の要件をシンプルに満たしつつ、上記の拡張を破綻なく追加できることを重視している。
