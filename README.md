# 講習会ウィザード デモ

講習会運営の暗黙知を、Markdownで書ける「実行可能な手順書」として試すデモです。

企画、開催準備、告知の3ページを進みながら、次の体験を確認できます。

- 入力した講習会情報を後続ページで再利用する
- Markdownのタスクリストをその場で完了する
- 内部連絡、TA募集、告知の文章を生成してコピーする
- 完了画面でウィザードを作っているMarkdown全体を表示する
- 完了後に経験者向けの具体質問と外部アンケート導線を表示する

## 起動方法

Go 1.23以上とNode.js 20以上を使います。

```sh
make setup
make run
```

ブラウザで <http://localhost:8180> を開いてください。`make run`はフロントを本番ビルドしてからGoサーバーを起動します。

アンケートURLは環境変数で差し替えられます。

```sh
FEEDBACK_URL="https://example.internal/forms/workshop-wizard" make run
```

未指定時は `https://example.com/workshop-wizard-feedback` をデモ用URLとして表示します。

## 開発

Goサーバーを起動したまま、別のターミナルでViteを起動すると変更を即時確認できます。

```sh
go run ./cmd/server
make dev-web
```

Viteは `/api` を `http://localhost:8180` へ転送します。

## 検証

```sh
make test
cd web && npm run build
```

状態は参加者ごとの試遊セッションとしてGoプロセスのメモリだけに保持します。ブラウザにはセッションIDだけを保存し、Goサーバーを再起動すると入力とタスク状態は消えます。

## Markdown記法

デモ定義は [`content/workshop.md`](content/workshop.md) です。扱う特殊構文は次だけです。

````text
{{course.name}}     入力欄
[[course.name]]     保存済みの値（見出し、本文、タスク、copy内で利用可）
- [ ]               チェック可能なタスク
```copy             コピー可能な文章
---                 ページ区切り
````

`{{ course.name }}`や`[[ course.name ]]`のように、括弧の内側へ空白を入れた書き方も利用できます。

ParserはGo、RendererはVueに分離しています。条件分岐、ループ、include、API呼び出し、任意式評価は実装していません。

## UI依存について

画面部品は `basiq-ui@0.1.0-beta.0` のButton、Card、ToggleButton、ThemeProviderを使っています。ライブラリに未提供の入力欄と、ページ配置に必要な箇所だけ、BasiQのデザイントークンを使った最小CSSを追加しています。

この版はnpm公開直後の安全待機期間中にも再現できるよう、公式npm tarball URLをlockfileの整合性ハッシュ付きで固定しています。

`reka-ui@2.10.1`は`basiq-ui`の通常依存として自動的にインストールされるため、このアプリから直接追加していません。`basiq-ui/styles.css`のフォント指定にはInterとM PLUS 1pが含まれますが、フォントファイル自体は同梱されません。現在はOSのフォールバックフォントを使い、デモに不要なフォント依存は追加していません。
