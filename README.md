# github-workshop-fujiyamamasatoshi

ワークショップの手順: 講師からの配布URLをご参照ください。

## Pomodoro アプリ

`pomodoro/` 配下に、ポモドーロタイマーの実装があります。

## ローカル起動

Go サーバーとして起動する場合:

```bash
cd pomodoro
go run ./cmd/server
```

ブラウザで `http://localhost:8080` を開いて確認できます。

## GitHub Pages デプロイ

このリポジトリには [`.github/workflows/deploy-github-pages.yml`](.github/workflows/deploy-github-pages.yml) があり、`main` ブランチへの push 時に `pomodoro/web` を GitHub Pages へ公開します。

公開URL: https://masatoshifujiyama.github.io/github-workshop-fujiyamamasatoshi/

1. リポジトリの Settings > Pages で Build and deployment を GitHub Actions に設定する
2. 変更を `main` へ反映する
3. Actions の Deploy GitHub Pages ワークフロー完了後、Pages URL に公開される

GitHub Pages 上ではバックエンド API を使わず、ブラウザ内でタイマー状態を管理して動作します（進捗データは `localStorage` に保存）。
