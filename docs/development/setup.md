# 開発環境セットアップ

## 前提

[mise](https://mise.jdx.dev/) が入っていること。**それ以外のツールの版はすべて `mise.toml` が持つ**。

## 2 コマンド

```sh
mise install     # mise.toml の [tools] を入れる
mise run setup   # git hooks を導入し、開発を始められる状態にする
```

これで完了する。`mise run setup` は冪等なので何度実行してもよい。

新しい言語やツールを足すときは、`mise.toml` の `[tools]` に版を pin し、
導入手順を `[tasks.setup]` へ足す。**この 2 コマンドで環境が整う状態を保つ**
（手順書に「あれも入れてください」を書き足さない）。

## API キー

kie.ai の API キーは [Infisical](https://infisical.com/) が持つ。`.infisical.json` が
参照先のワークスペースを指すので、初回だけ認証する。

```sh
infisical login
```

以降、API キーを要するコマンドは `infisical run` 経由で実行する。
シークレットを `.env` やシェルの環境変数に置かない。

```sh
infisical run -- <command>
```

CLI 自身は環境変数 `KIE_AI_API_KEY` を優先し、無ければ設定ファイルから読む。
設定ファイルは `kie-ai-cli config set api_key <value>` が 0600 で書く。
開発中は前者を Infisical が注入するので、設定ファイルは作らなくてよい。

外部 API への疎通テストは `e2e` タグで分離してある。`mise run test` には
含まれないので、鍵を注入して明示的に走らせる。

```sh
infisical run -- go test -tags e2e ./...
```

## カタログの再生成

`mise run catalog` が `docs.kie.ai/llms.txt` を起点に英語版の API ページを巡回し、
`internal/catalog/catalog.json` を書き直す。API キーは要らない。

想定外のページ（OpenAPI が無い・パスが複数・モデル ID が一意でない・Market 以外で
taskId を返す）に当たったら **カタログを書かずに落ちる**。取りこぼしを黙って落とすと、
必要になるまで誰も気づかないからである。落ちたら理由に挙がった URL を読み、
生成器を直すか、モデルでないページなら `internal/catalog/gen/pairs` の除外表へ足す。
中国語版のページは URL が `/cn/` でなくても、ページのタグ（`docs/zh-CN/…`）で除外される。

231 ページを取りに行くので、開発中に何度も回すときはページを再利用する。

```sh
mise run catalog -- --pages-dir .tmp/catalog-pages
```

生成器は `required` をどこにも持たず実測もされていないモデルの ID を **stdout** へ
1 行ずつ出す（進捗や結果の報告は stderr）。`task run` の送信前検証が効かないまま
投入できるモデルであり、日次の `catalog-refresh` がこれを PR 本文へ写す。実測して
`internal/catalog/gen/required.go` の表へ足すと消える。

生成結果が前回と 1 バイトも変わらないときは、**何も書かずに終わる**。
変わったときだけ `catalog.json` と、隣の `internal/catalog/generated_at.txt`
（実行日を UTC の `YYYY-MM-DD` で 1 行）を書き換える。定期実行が中身の変わらない
PR を出さないためで、**この日付を手で書き換えない**。

シェル補完が読む索引 `internal/catalog/index.tsv`（`id / category / vendor` を
タブ区切りで 1 モデル 1 行）も同じ実行が書く。カタログからの導出物なので
**手で編集しない**。コミット済みの両者が食い違っていないことは `mise run test` が
byte 比較で落とす。索引だけが消えた場合は、カタログが変わらなくても書き直す
（日付はカタログを説明するものなので動かさない）。

これら 3 ファイルはバイナリへ焼き込まれ、うち `catalog.json` と
`generated_at.txt` の 2 件が Release 資産として公開される（`catalog update` の
取得先）。索引は公開せず、取得側がカタログから導出する。生成日から 90 日
（`catalog.MaxAge`）を過ぎたカタログは、焼き込み・手元のどちらであっても
その旨を警告する。

## タスク

`mise tasks` で一覧できる。

| タスク | 内容 |
|---|---|
| `mise run setup` | git hooks の導入 |
| `mise run lint:docs` | ドキュメントの書式契約の検査 |
| `mise run lint:go` | Go の静的検査 |
| `mise run test` | Go のテスト（cgo 無し・`e2e` タグを除く） |
| `mise run catalog` | docs.kie.ai を巡回してカタログを再生成する |
| `mise run build` | 手元向けの単一バイナリを `dist/` に作る |
| `mise run build-all` | 配布対象の 3 OS 向けにクロスビルドし、成果物を検査してチェックサムを作る |
| `mise run check` | フルチェック（`lint:docs`・`lint:go`・`test`・`build-all` を束ねる） |

`mise run build-all` はカタログと索引の**それぞれ 1 行**が成果物の中に現れることを
確認する。両者は別の embed なので、片方だけが抜けても他方の検査は通ってしまう。

同じタスクが `dist/checksums.txt`（名前は `dist/` からの相対）まで書く。環境変数
`KIE_AI_VERSION` を渡すと版を ldflags で焼き込み、5 つすべてに入っていることと、
手元向けの 1 つの `--version` がその版を返すことを確認する。**リリースはこのタスクを
呼ぶだけ**なので、公開の手順は PR の CI が毎回通る（渡さない場合は従来どおり
Go ツールチェーンが記録した版を返す）。

## 何が検査されるか

`mise run lint:docs` と `mise run lint:go` が次を通す。放置すると必ず膨らむものと、機械が答えを持つものだけを見る。

| 対象 | 主な検査 |
|---|---|
| 各 `INDEX.md` | 1 行の上限／エントリ書式／補足ラベルの固定／**エントリ名 ⇔ 実在ファイルの双方向一致**／散文の禁止 |
| `roadmap.md` | 1 行の上限／**入れ子の禁止**／完了項目に依存を残さない／課題番号の重複なし／見出しの制限 |
| Go のコード | `gofmt` 未適用のファイルが無いこと／`go vet ./...` |

`mise run test` は `internal/catalog/catalog.json` そのものも検査する。生成器が
通ることと、**コミット済みのカタログが揃っていること**は別の話だからである。
索引が同じカタログからの導出と byte 一致することも、ここで落とす。

補完スクリプトの構文検査（`bash -n` / `zsh -n`）も `mise run test` に入る。
当該シェルが無い環境では skip する。**時間の検査は置かない**。実測は
`.tmp/spira-evidence/timing.py` のように手元で回す（CI の時計は負荷を測る）。

pre-commit フックが走らせるのは `scripts/check-docs-format.py` だけである。
Go の検査はツールチェーンを要してフックには重いので、`mise run lint:go` と CI に置く。

書式の定義は [`../document_system/templates/`](../document_system/templates/) にある。

書式の検査器は **Python 3 標準ライブラリのみ**で動く。開発環境の有無に関わらず
走らせられ、言語やツールチェーンを増やしても影響を受けない。

## CI

CI は PR の変更範囲で実行内容を分ける。どちらも `mise install` の後に mise タスクを
呼ぶだけで、検査の中身は `mise.toml` を SSoT とする（CI 側で二重定義しない）。

| 変更範囲 | 実行 |
|---|---|
| `docs/` 配下のみ | `mise run lint:docs`（書式契約だけ） |
| それ以外を含む | `mise run check`（3 OS 分のビルドまで含むフルチェック） |

検査を足すときは `mise.toml` の `[tasks.check]` の `depends` に加える。CI は変えない。
必須ステータスチェックには、どちらの分岐でも結果を返す `result` ジョブを指定する。

書式契約もビルドの前提も、レビューの目視ではなく **機械的に落とす**
（規約を文章で定めるだけでは守られない）。

PR の検査とは別に、カタログの追従を 2 つのワークフローが回す。

| ワークフロー | 内容 |
|---|---|
| `catalog-refresh` | 日次（03:27 JST）と手動で `mise run catalog` を回し、差分があれば `catalog-refresh` ブランチへ force push して PR を出す |
| `catalog-publish` | main の `catalog.json` / `generated_at.txt` 更新を tag `catalog` の Release 資産 2 件へ上げる |

差分が無い日は PR を作らない。差分があった日は同じジョブで `mise run check` まで
通してから PR を出す。`GITHUB_TOKEN` が作った PR には CI が
走らないので、検査結果は PR 本文に残す。既に open な PR があればブランチと本文の
更新に留め、PR を積み上げない。本文の「required を持たない未実測のモデル」は
その日の巡回の結果なので、**既存 PR でも本文を作り直す**。

どちらも失敗したら黙って終わらない。label `catalog-refresh` の open issue が
無ければ run URL 付きで起票し、あればコメントを足す。**定期実行の失敗は誰も
見ていないところで起きる**ので、気づく経路を run 履歴の目視に委ねない。

CLI バイナリの配布はもう 1 つのワークフローが持つ。起点が定期実行ではなく人である
ことだけが、上の 2 つとの違いである。

| ワークフロー | 内容 |
|---|---|
| `release` | tag `v*` の push で `mise run test` と `mise run build-all` を通し、バイナリ 5 件と `checksums.txt` を tag の Release へ上げる |

失敗を起票しないのはここだけである。**タグを打った本人がその場にいる**ので、
気づく経路が run 履歴の目視で足りる。`--latest` を明示するのは、tag `catalog` の
Release と `/releases/latest` を取り合わせないためで、README の入手手順は
`/releases/latest/download/` を叩く。
