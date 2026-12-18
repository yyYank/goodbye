# goodbye

<p align="center">
<img align="center" src="https://github.com/yyYank/goodbye/blob/main/logo.png" width=400 height="auto" />
</p>

---


`goodbye` は、macOS を中心とした **開発環境のパッケージ管理を段階的に整理・移行するための CLI ツール**です。  
「一気に置き換えない」「dry-run 前提」「依存の所在を明確にする」を基本思想としています。

## 特徴

- Homebrew 環境の **export / import**
- npm / pnpm / Go / Cargo / uv の **export / import**
- Claude Code / Codex の会話履歴（jsonl）の **export / import**
- Homebrew → **mise / asdf** への段階的移行（brew --mise, brew --asf）
- **dotfiles リポジトリの同期・インポート**
- ユーザー定義コマンドによる柔軟な取得

---

## 技術スタック

- 言語: **Go**
- CLI フレームワーク: **cobra**
- 設定: **TOML**（`~/.goodbye.toml`）
- 配布形態: 単一バイナリ

---

## インストール

```bash
go install github.com/yyYank/goodbye@latest
````

またはリポジトリを clone して

```bash
go build
```

---

## コマンド概要

```text
goodbye
├── export
│   ├── brew
│   ├── mise
│   ├── npm
│   ├── pnpm
│   ├── go
│   ├── cargo
│   ├── uv
│   ├── claude
│   └── codex
├── import
│   ├── brew
│   ├── mise
│   ├── npm
│   ├── pnpm
│   ├── go
│   ├── cargo
│   ├── uv
│   ├── claude [--rewrite <old>=<new>]
│   ├── codex [--rewrite <old>=<new>]
│   └── dotfiles [--url <repository-url>]
├── status
├── edit
├── uninstall <npm|pnpm|go|cargo|uv|brew>
├── convert
└── brew
    ├── --mise
    └── --asdf
```

環境に変更を加えるコマンドは **デフォルトで dry-run** です。
実際に変更を行う場合は `--apply` を明示的に指定します。

---

## グローバルインストールの削除

mise への移行後などに、元の管理元に残ったパッケージを削除します。
削除元は必ず明示します。名前の直接指定、`--all`、`--file`、`--tui` のいずれかを選びます。
通常は dry-run で、実際の削除には `--apply` が必要です。

```sh
# 個別指定（複数指定も可能）
goodbye uninstall npm prettier
goodbye uninstall npm prettier --apply
goodbye uninstall go github.com/yyYank/goodbye --apply

# 指定した管理元のグローバルインストールを全件選択
goodbye uninstall go --all
goodbye uninstall npm --all --apply

# export のテキストファイルから選択。バージョン付きなら一致を確認
goodbye uninstall go --file ~/Downloads/go-export/go-tools.txt --apply

# 矢印キー・Space で複数選択する対話画面
goodbye uninstall npm --tui
goodbye uninstall npm --tui --apply
```

対話画面では上下矢印または `j/k` で移動し、Space で選択を切り替えます。
`h` / 左矢印で選択解除、`l` / 右矢印で選択、`a` で全選択・全解除、Enter で確定します。
`q` または Ctrl-C でキャンセルできます。長い一覧はカーソル移動に合わせてページが切り替わります。
`--apply` 付きでも選択直後には削除せず、対象を表示して `delete` と入力したときに削除します。
macOS / Linux の端末と `stty` を利用し、新しいライブラリへの依存はありません。
対話画面を閉じると端末の入力設定を復元します。パイプ入力では `--file` や個別指定を利用してください。

| 管理元 | 削除方法・対象 |
| --- | --- |
| npm | `npm uninstall -g`。現在の npm のグローバル領域 |
| pnpm | `pnpm remove -g`。現在の pnpm のグローバル領域 |
| Go | `GOBIN`、未設定なら先頭の `GOPATH/bin` にある Go 実行ファイルをビルド情報で特定して削除 |
| Cargo | `cargo uninstall --root ...`。`CARGO_INSTALL_ROOT`、Cargo home の `install.root`、Cargo home の順で対象領域を決定 |
| uv | `uv tool uninstall`。現在の uv tool 領域 |
| Homebrew | `brew uninstall --formula` / `--cask`。tap 自体は削除しない |

全件指定はその管理元の**現在の環境**が対象で、別の Node/Go バージョンなどの領域は横断しません。
Go はパッケージの完全なコマンドパスで指定します。シンボリックリンク、Go のビルド情報がないファイル、
Go ランタイム本体は対象外です。削除直前にもファイルが置き換わっていないか確認します。
既知の mise 個別ツール領域（`MISE_DATA_DIR` を含む）をネイティブの削除先に指定した場合は拒否します。
mise の設定変更・キャッシュ削除・別領域の同名ツールの削除は行いません。

対象が見つからない、同名の候補が複数ある、指定したバージョンが違う場合は、削除開始前にエラーにします。
Homebrew の formula と cask が同名なら `formula:name` / `cask:name` で指定できます。
Homebrew は依存関係チェックを無効化せず、同種の選択対象をまとめて渡します。
削除中に管理元のコマンドが失敗した場合はそこで停止します。既に成功した削除は元に戻しません。
Cargo の相対 `install.root` は未対応のため、絶対パスの `CARGO_INSTALL_ROOT` を指定してください。

---

## インストールコマンドを mise 向けに変換

README などのインストールコマンドを引数または標準入力で渡します。
引数はクオート不要で、複数語をそのまま渡せます。
`convert` はコマンド文字列を出力するだけで、インストールや設定変更は実行しません。
`--apply` は不要です。変換先はデフォルトで `mise` です。
既存の `goodbye convert --to mise ...` という明示指定も引き続き使えます。

```sh
goodbye convert npm i @anthropic-ai/claude-code
# mise use -g npm:@anthropic-ai/claude-code

goodbye convert go install github.com/foo/bar@latest
# mise use -g go:github.com/foo/bar@latest

goodbye convert 'npm install -g prettier@3.6.2'
# mise use -g npm:prettier@3.6.2

echo 'cargo install ripgrep --version 14.1.1' | goodbye convert
# mise use -g cargo:ripgrep@14.1.1
```

| 対応する入力 | 出力 |
| --- | --- |
| `go install github.com/foo/bar@v1.2.3` | `mise use -g go:github.com/foo/bar@v1.2.3` |
| `npm install -g prettier` / `npm i -g prettier` | `mise use -g npm:prettier` |
| `npm install prettier` / `npm i prettier` | `mise use -g npm:prettier` |
| `pnpm add -g prettier` | `mise use -g npm:prettier` |
| `cargo install ripgrep` | `mise use -g cargo:ripgrep` |
| `cargo install ripgrep --version 14.1.1` | `mise use -g cargo:ripgrep@14.1.1` |
| `uv tool install ruff` | `mise use -g pypi:ruff` |
| `uv tool install ruff==0.9.1` | `mise use -g pypi:ruff@0.9.1` |

Python の変換先は mise の現行名である [`pypi:` backend](https://mise.jdx.dev/dev-tools/backends/pipx.html) です。
npm のスコープ付きパッケージにも対応します。バージョンを省略した入力にはバージョンを補いません。

標準入力では複数行をまとめて変換できます。各行は上記の引数順で、1コマンド・1パッケージに対応します。
引数で渡す場合はクオートなしで複数語をそのまま渡せます。クオートで囲むこともできます。
`--to` / `--from` フラグはインストールコマンドより前に指定します。
Go は `@version` が必須、Cargo の `--version` は完全なバージョン（例: `14.1.1`）、
Python のバージョン指定は `==version` に対応します。バージョン範囲は未対応です。
未知のオプション、URL・ローカルパス指定、同一行の複数コマンド、パイプ、リダイレクト、
変数展開・コマンド置換などは意味を落として変換せず、エラーにします。
成功時の標準出力は変換済みコマンドだけです。全行を検証してから入力順に出力し、
入力エラー時は標準出力を空にして、標準エラーに行番号と説明を出して非ゼロで終了します。

```sh
# 1行ごとに go install / npm install -g などが書かれたファイル
cat ~/Downloads/go-export/go-installs.sh | goodbye convert

# goodbye export が書き出したパッケージ一覧（標準出力のログではなくファイル）
cat ~/Downloads/go-export/go-tools.txt | goodbye convert --from go
cat ~/Downloads/npm-export/npm-global.txt | goodbye convert --from npm
```

`--from` は `go` / `npm` / `pnpm` / `cargo` / `uv` に対応し、export のテキスト形式を読みます。
Go は `module@version`、npm / pnpm は `package` または `package@version`、
Cargo は `crate@version`、uv は `package==version` を変換します。
`--from` 省略時は入力から変換元を推測し、`--to` 省略時は `mise` に変換します。
完全なインストールコマンドに加えて、次のパッケージ指定もそのまま渡せます。

```sh
goodbye convert github.com/d-kuro/gwq/cmd/gwq@v0.0.14
# mise use -g go:github.com/d-kuro/gwq/cmd/gwq@v0.0.14

goodbye convert @scope/tool@1.2.3
# mise use -g npm:@scope/tool@1.2.3

goodbye convert ruff==0.9.1
# mise use -g pypi:ruff@0.9.1
```

推測は文字列の形式だけで行い、レジストリへの問い合わせやコマンド実行は行いません。
ドメイン付きの `path@version` は Go、`@scope/package` は npm、`package==version` は Python として扱います。
`prettier` や `ripgrep@14.1.1` など、形式だけでは区別できない指定は `--from` を求めるエラーにします。
明示した `--from` は推測より優先します。標準入力ではコマンドと判別可能なパッケージ指定を混在させられます。

どちらも空行と行全体のコメント（`#`、シバンを含む）を読み飛ばします。
空行・コメントだけの入力はエラーです。`.sh` は実行しないため、`set -e`、ループ、
行継続、行末コメントなどのシェル構文は未対応としてエラーにします。

---

## pnpm / Go / Cargo / uv の移行

ツール名とインストール済みバージョンを保存し、別環境で復元します。
対象のパッケージマネージャーは事前にインストールしてください。

| コマンドの対象 | 出力ファイル | 保存形式 |
| --- | --- | --- |
| `pnpm` | `pnpm-global.txt` | `@scope/name@1.2.3` または `name@1.2.3` |
| `go` | `go-tools.txt` | `example.com/tools/cmd/tool@v1.2.3` |
| `cargo` | `cargo-tools.txt` | `crate-name@1.2.3` |
| `uv` | `uv-tools.txt` | `tool-name==1.2.3` |

```bash
# pnpm を go / cargo / uv に置き換えて利用できます
goodbye export pnpm --dir ~/goodbye-export
goodbye export pnpm --dir ~/goodbye-export --apply
goodbye import pnpm --dir ~/goodbye-export
goodbye import pnpm --dir ~/goodbye-export --apply --continue
```

- export の dry-run は一覧を取得・表示しますが、ファイルは作りません。
- import の dry-run はファイルを検証して予定コマンドを表示し、インストールしません。
- import は空行・`#` コメント・重複を無視し、全行を検証してから実行します。
- `--continue` は失敗後も続行しますが、1件でも失敗するとエラー終了します。
- `--verbose` はインストール出力を表示します。失敗時の出力は指定なしでも表示します。

対応範囲・除外条件は [USAGE.md](USAGE.md#pnpm--go--cargo--uv-の移行) を参照してください。

### mise 管理へまとめて移行

npm / pnpm / Go / Cargo / uv は `--format mise` を指定すると、固定バージョン付きのツール設定を同じ `.mise.toml` に集約できます。省略時は従来のテキスト形式です。

```bash
goodbye export npm --format mise --dir ~/goodbye-export --apply
goodbye export go --format mise --dir ~/goodbye-export --apply

# 復元内容を確認してから、mise のグローバル設定へ登録
goodbye import mise --dir ~/goodbye-export --global
goodbye import mise --dir ~/goodbye-export --global --apply
```

同じツール・バージョンは重複させず、異なるバージョンとの競合はファイルを変更せずエラーにします。既存設定の値は保持しますが、項目追加時に TOML を再整形するためコメントは保持しません。
詳細は [mise 形式の利用手順](USAGE.md#mise-形式でまとめて管理する) を参照してください。

## 会話履歴の export / import（Claude Code / Codex）

`history.jsonl` とセッションの jsonl を、ディレクトリ構造を保ったまま `<dir>/claude/` `<dir>/codex/` にコピーします。

| 対象 | 元の場所 | 書き出し先 |
| --- | --- | --- |
| claude | `~/.claude/history.jsonl`, `~/.claude/projects/**/*.jsonl` | `<dir>/claude/` |
| codex | `~/.codex/history.jsonl`, `~/.codex/sessions/**/*.jsonl` | `<dir>/codex/` |

```bash
# dry-run（デフォルト）で件数を確認してから実行
goodbye export claude --dir ~/goodbye-export --apply
goodbye import claude --dir ~/goodbye-export --apply

# ホームディレクトリが違うマシンへ移す場合はパスを書き換える
goodbye import claude --dir ~/goodbye-export --rewrite /Users/old=/Users/new --apply
```

- jsonl 以外のファイル（`memory/` の `.md` など）は対象外です
- import 時、既にあるセッションファイルはスキップし、`history.jsonl` はインポート先に無い行だけを追記します
- `--rewrite` を指定しない場合、ディレクトリ名もパスもそのまま取り込みます。指定すると jsonl 内のパスと `projects/` のディレクトリ名を書き換えます（複数指定可）
- `--source`（export）/ `--target`（import）で `~/.claude` `~/.codex` 以外の場所を指定できます

## `goodbye export brew`

現在の Homebrew 環境を **最小かつ意図的な粒度**で書き出します。

### デフォルトの取得内容

* formula: `brew list --installed-on-request`
* cask: `brew list --cask`
* tap: `brew tap`

### 実行例

```bash
goodbye export brew --dir ~/goodbye-export
```

### 出力例

```text
goodbye-export/
├── formula.txt   # formula 一覧
├── cask.txt      # cask 一覧
└── tap.txt       # tap 一覧
```

---

## `goodbye import brew`

`goodbye export brew` で作成したファイル群を使い、
**新しい PC に Homebrew 環境を再構築**します。

### 実行例

```bash
# dry-run（デフォルト）
goodbye import brew --dir ~/goodbye-export

# 実行
goodbye import brew --dir ~/goodbye-export --apply
```

### オプション

* `--only formula|cask|tap`
* `--skip-taps`
* `--continue`（エラーがあっても継続）

---

## `goodbye brew --mise`

Homebrew で管理しているツールのうち、
**mise で管理可能なものを抽出し、段階的に移行**します。

### 動作フロー

1. Homebrew formula 一覧を取得
2. 正規化（例: `python@3.12 → python`）
3. `mise registry` と突合
4. 移行候補を表示
5. confirm（y/N）
6. `mise install`
7. 簡易疎通確認
8. 成功したもののみ `brew uninstall`

### 実行例

```bash
# 確認のみ
goodbye brew --mise

# 実行
goodbye brew --mise --apply
```

---

## `goodbye brew --asdf`

Homebrew → asdf 移行を補助します。

### 注意点

* asdf は **version 指定が必須**になりやすいため、
  `.tool-versions` を基準に動作します
* brew の一覧だけからの完全自動移行は行いません

### 実行例

```bash
goodbye brew --asdf
goodbye brew --asdf --apply
```

---

## `goodbye edit`

`~/.goodbye.toml` 設定ファイルを**お好みのエディタで開きます**。

### 実行例

```bash
# デフォルトエディタで開く（$EDITOR 環境変数、なければ vim）
goodbye edit

# エディタを指定して開く
goodbye edit --editor vim
goodbye edit --editor emacs
goodbye edit --editor nano
goodbye edit --editor code
```

### オプション

* `--editor, -e` : 使用するエディタを指定（デフォルト: `$EDITOR` または `vim`）

### 動作

1. `~/.goodbye.toml` が存在しない場合は自動的に作成
2. 指定されたエディタ（またはデフォルト）で設定ファイルを開く

---

## `goodbye import dotfiles`

dotfiles リポジトリから、**設定ファイルやディレクトリをホームディレクトリに配置**します。
`--url` オプションを指定すると、リポジトリのクローン・同期も同時に行います。

### 実行例

```bash
# dry-run（デフォルト）
goodbye import dotfiles

# 実行
goodbye import dotfiles --apply

# リポジトリをクローン/同期してからインポート
goodbye import dotfiles --url https://github.com/username/dotfiles --apply

# カスタムパスを指定
goodbye import dotfiles --url https://github.com/username/dotfiles --path ~/my-dotfiles --apply

# コピーモード（シンボリックリンクの代わり）
goodbye import dotfiles --apply --copy

# バックアップなし
goodbye import dotfiles --apply --no-backup

# エラーがあっても継続
goodbye import dotfiles --apply --continue
```

### 動作

1. `--url` が指定された場合、リポジトリをクローンまたは pull
2. `~/.goodbye.toml` の `[dotfiles]` 設定を読み込み
3. 指定されたファイル（`.zshrc`, `.vimrc` など）をホームディレクトリに配置
4. 指定されたディレクトリ（`directories` 設定）をホームディレクトリに配置
5. デフォルトでシンボリックリンクを作成（`--copy` でコピーモード）
6. 既存ファイル/ディレクトリがある場合はバックアップを作成（`--no-backup` で無効化）

---

## 設定ファイル（`~/.goodbye.toml`）

`goodbye` の取得挙動は `~/.goodbye.toml` によってカスタマイズできます。

### 基本例（デフォルトと同等）

```toml
[brew.export]
formula_cmd = "brew list --installed-on-request"
cask_cmd    = "brew list --cask"
tap_cmd     = "brew tap"
```

### 例: formula をすべて取得する（非推奨だが可能）

```toml
[brew.export]
formula_cmd = "brew list"
cask_cmd    = "brew list --cask"
tap_cmd     = "brew tap"
```

### 例: 出力を整形して保存する（パイプ可）

```toml
[brew.export]
formula_cmd = "brew list --installed-on-request | sort -u"
cask_cmd    = "brew list --cask | sort -u"
tap_cmd     = "brew tap | sort -u"
```

> 注意
> パイプや複合コマンドを含む場合、`goodbye` はシェル経由でコマンドを実行します。
> **信頼できるコマンドのみ**を設定してください。

### dotfiles 設定例

```toml
[dotfiles]
repository = "https://github.com/username/dotfiles"
local_path = "~/.dotfiles"
source_dir = "macOS"  # リポジトリ内のサブディレクトリ（オプション）
files = [".zshrc", ".vimrc", ".tmux.conf", ".gitconfig"]
symlink = true   # false にするとコピーモード
backup = true    # 既存ファイルのバックアップ

# ディレクトリ単位でのインポート
[[dotfiles.directories]]
source = "macOS/claude"  # リポジトリ内のディレクトリ
target = ".claude"       # ホームディレクトリからの相対パス
```

### 設定項目

| キー | 説明 | デフォルト |
|------|------|-----------|
| `repository` | dotfiles リポジトリの URL | （なし） |
| `local_path` | ローカルのクローン先 | `~/.dotfiles` |
| `source_dir` | リポジトリ内のソースディレクトリ（files用） | （ルート） |
| `files` | インポートするファイル一覧 | `.zshrc`, `.bashrc` など |
| `directories` | インポートするディレクトリのマッピング | （なし） |
| `symlink` | シンボリックリンクを使用 | `true` |
| `backup` | 既存ファイル/ディレクトリをバックアップ | `true` |

### 適用範囲

* `goodbye export brew` が `brew.export.*_cmd` を参照します
* `goodbye import brew` は export 済みのファイルを入力として使用します
* `goodbye import dotfiles` が `dotfiles.*` を参照します

---

## 設計思想

* dry-run をデフォルトにする
* 「全部を一気に置き換えない」
* 依存の所在を常に見える化する
* GUI アプリ（cask）は無理に移行しない
* ランタイム管理は専用ツールへ切り出す

---

## 想定される利用フロー

### 新 PC への移行

```bash
# 旧 PC
goodbye export brew --dir ~/goodbye-export --apply

# 新 PC
goodbye import brew --dir ~/goodbye-export --apply
```

### brew 依存を削減しmiseへ移行(tap以外)

```bash
goodbye brew --mise
goodbye brew --mise --apply
```

### dotfiles の同期・インポート

```bash
# dotfiles リポジトリを同期してインポート
goodbye import dotfiles --url https://github.com/username/dotfiles --apply

# 既に同期済みなら直接インポート
goodbye import dotfiles --apply
```

---

## 将来拡張（予定）

* `goodbye brew --uv`
* toml manifest 対応

---

## 注意事項

* GUI アプリ（cask）に完全な移行先はないためこのコマンドの対象外です。nixなどを選択肢としてください
* DBなどの常駐サービスは goodbye brew 対象外を推奨します
* 実行は自己責任で行ってください

---

## ライセンス

Apache 2
