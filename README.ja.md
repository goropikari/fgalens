# FGA Lens

FGA Lens は、OpenFGA の authorization model と relationship tuple をブラウザで確認・可視化する Go 製 Web アプリケーションです。最新 model と tuple の可視化に加え、Store・model・tuple の基本的な管理にも対応しています。

> このプロジェクトは、AI による実装・レビュー支援を取り入れた対話的な Vibe Coding のワークフローで開発されています。

[English version](README.md)

## 機能

- tuple と authorization model の関係をグラフ表示
- object・relation・user による tuple 検索
- 認可 Check と関係パスの表示
- OpenFGA Store の一覧・作成・選択・削除
- OpenFGA DSL による Authorization Model の登録
- tuple の単体追加・JSON による一括追加
- tuple の確認付き削除
- グラフの SVG／PNG 出力

## 必要なもの

- Go 1.26 以上
- OpenFGA API の URL と認証トークン

## 起動

API URL とトークンを設定して起動します。

```sh
export OPENFGA_API_URL=https://api.openfga.example
export OPENFGA_AUTH_TOKEN=...
go run ./cmd/fgalens serve
```

`OPENFGA_STORE_ID` は任意です。Store は次の順序で選択されます。

1. ブラウザのセッション Cookie に保存された有効な Store
2. `OPENFGA_STORE_ID`
3. OpenFGA が返す Store 一覧の先頭

Store が存在しない場合は、画面から作成できます。選択中の Store はセッション Cookie に保持され、URL には含まれません。

デフォルトの待受先は `127.0.0.1:8080` です。

```sh
OPENFGA_VISUALIZER_ADDR=127.0.0.1:9090 go run ./cmd/fgalens serve
go run ./cmd/fgalens serve --addr 127.0.0.1:9090
```

`serve` は省略できるため、`go run ./cmd/fgalens` でも起動できます。

ブラウザで <http://127.0.0.1:8080> を開いてください。tuple は `object`・`relation`・`user` で検索できます。1ページの取得上限は1,000 tuple で、続きがある場合は画面下部のリンクから取得できます。

## Store・Model・tuple の管理

ヘッダーに Store 選択と Store 作成ボタンがあります。Store 名と ID を同時に確認できます。Store の削除には確認が必要で、選択中の Store を削除すると別の Store に切り替わります。

画面内には折りたたみ式の管理セクションがあります。

- **Model 管理**では、OpenFGA DSL 全体を入力して新しい Authorization Model を登録できます。初期値としてデモ用 model が入力されています。
- **tuple 管理**では、1件ずつの追加と JSON 配列による一括追加に対応しています。

  ```json
  [
    {
      "user": "user:alice",
      "relation": "viewer",
      "object": "document:report"
    }
  ]
  ```

tuple の操作には Authorization Model が必要です。既存 tuple は tuple 一覧から削除できます。

## Docker

```sh
docker build -t fgalens .
docker run --rm -p 127.0.0.1:8080:8080 \
  -e OPENFGA_API_URL=https://api.openfga.example \
  -e OPENFGA_AUTH_TOKEN=... \
  fgalens
```

## Docker Compose のデモ

Compose で OpenFGA、デモ用 model・tuple の投入、FGA Lens をまとめて起動できます。

```sh
docker compose up --build -d
```

<http://127.0.0.1:8080> を開いてください。デモ用 model と tuple は [`demo/store.fga.yaml`](demo/store.fga.yaml) に定義されています。この構成の OpenFGA はメモリストレージを使うため、サービスを停止するとデータは消えます。

確認例:

- `user:alice` / `viewer` / `document:design` は group userset と parent 経由で許可されます。
- `user:alice` / `viewer` / `document:roadmap` は拒否され、到達可能な起点側と対象側の領域が別々に表示されます。

デモを停止してデータを削除するには、次を実行します。

```sh
docker compose down -v
```

## セキュリティ

OpenFGA のトークンはサーバー側だけで保持し、ブラウザには渡しません。FGA Lens 自体にはユーザー認証・認可がないため、アクセスできるユーザーは Store・model・tuple を管理できます。信頼できないネットワークに公開する場合は、リバースプロキシなどのアクセス制御で保護してください。

## 開発

```sh
make fmt
go test ./...
go vet ./...
```
