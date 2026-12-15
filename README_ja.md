Csvi - ターミナル用 CSV エディタ
============================

<!-- go run github.com/hymkor/example-into-readme/cmd/badges@master | -->
[![Go Test](https://github.com/hymkor/csvi/actions/workflows/go.yml/badge.svg)](https://github.com/hymkor/csvi/actions/workflows/go.yml)
[![License](https://img.shields.io/badge/License-MIT-red)](https://github.com/hymkor/csvi/blob/master/LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/hymkor/csvi.svg)](https://pkg.go.dev/github.com/hymkor/csvi)
[![GitHub](https://img.shields.io/badge/github-repo-blue?logo=github)](https://github.com/hymkor/csvi)
<!-- -->

( [\<English\>](./README.md) / **\<Japanese\>** )

**Csvi** は、UNIX系システムや Windows のターミナル上で動作する CSV エディタです。

![image](./csvi.gif)

## 主な特徴

- **保存時の差分が最小**  
  編集していないセルは、元のテキストの表現（改行コード、二重引用符、BOM、エンコーディング、区切り文字など）を極力維持します。  
  そのため、本当に加えた変更だけが差分として現れます。実データを安全に編集したい場合に最適です。

- **vi風のカーソル移動、Emacs風のセル編集**  
  `h/j/k/l` などで移動、`Ctrl` 系のキーで編集できます。  
  （v1.21.1 より、セル編集の中止は `Esc` から `Ctrl-G` にかわりました）

- **ファイル／標準入力の両方に対応**  
  CSVファイルを直接開くだけでなく、パイプ経由のデータも読み込めます。

- **高速な起動とバックグラウンド読込**  
  ファイルをすばやく開きつつ、読み込み処理は裏で進行します。

- **変更の視覚的な表示**  
  編集したセルには下線が表示され、`u`キーで変更前の状態に戻せます。

- **元データの構文情報を表示**  
  引用符の有無、区切り文字、文字コードなどの詳細を、画面最下行に表示します。

- **多様な文字コードのサポート**  
  - UTF-8（デフォルト）  
  - UTF-16  
  - Windows の現在のコードページ（自動検出）  
  - [IANA registry] に登録された任意のエンコーディング（`-iana NAME` で指定）

- **配色設定**
  - 既定では黒背景向けの配色です。
  - `-rv` オプションで白背景向け配色に切り替えられます。
  - 環境変数 `NO_COLOR` が定義されている場合はカラー表示を抑制します( https://no-color.org/ )

[IANA registry]: http://www.iana.org/assignments/character-sets/character-sets.xhtml

[@emisjerry](https://github.com/emisjerry) さんによる [紹介動画](https://www.youtube.com/watch?v=_cxBQKpfUds)

Install
-------

### Manual Installation

[Releases](https://github.com/hymkor/csvi/releases) よりバイナリパッケージをダウンロードして、実行ファイルを展開してください

> &#9888;&#65039; Note: macOS用バイナリは実験的ビルドで、検証できていません。
> もし何らかの問題を確認されましたらお知らせください！

<!-- go run github.com/hymkor/example-into-readme/cmd/how2install@master ja | -->

### [eget] インストーラーを使う場合 (クロスプラットフォーム)

```sh
brew install eget        # Unix-like systems
# or
scoop install eget       # Windows

cd (YOUR-BIN-DIRECTORY)
eget hymkor/csvi
```

[eget]: https://github.com/zyedidia/eget

### [scoop] インストーラーを使う場合 (Windowsのみ)

```
scoop install https://raw.githubusercontent.com/hymkor/csvi/master/csvi.json
```

もしくは

```
scoop bucket add hymkor https://github.com/hymkor/scoop-bucket
scoop install csvi
```

[scoop]: https://scoop.sh/

### "go install" を使う場合 (要Go言語開発環境)

```
go install github.com/hymkor/csvi/cmd/csvi@latest
```

`go install` は `$HOME/go/bin` もしくは `$GOPATH/bin` へ実行ファイルを導入するので、`csvi` を実行するにはそのディレクトリを `$PATH` に追加する必要があります。
<!-- -->

Usage
-----

```
$ csvi {options} FILENAME(...)
```

or

```
$ cat FILENAME | csvi {options}
```

※標準入力からデータを読み込んだ場合は `w` キーなどによる保存先のデフォルトは `-` (=標準出力) となります

Options

* `-help` 本ヘルプを表示
* `-h int` ヘッダ行の行数
* `-c` 列区切りにカンマを使う(拡張子が `.csv` の時のデフォルト動作)
* `-t` 列区切りにタブを使う(拡張子が `.csv` でない時のデフォルト動作)
* `-semicolon` 区切りにセミコロンを使う
* `-iana string` 非UTF8テキストを読み書きする時の [IANA名] を指定する
* `-16be` UTF-16BE と判断する
* `-16le` UTF-16LE と判断する
* `-auto string` 自動処理 (テストコード用)
* `-nonutf8` UTF-8 と判断しない
* `-w widths` セルの幅を設定 (例: `-w 14,0:10,1:20` 1列目は10桁,2列目は20桁,他は14桁とする)
* `-fixcol` セルの挿入削除を禁止する (`i`, `a` と`d`で始まるコマンドの幾つかを無効化)
* `-p` ヘッダー行を保護する
* `-readonly` 読み取り専用モード
* `-rv` 反転表示を有効にする（文字色と背景色を反転）
* `-bold` 全テキストをボールドで表示
* `-no-color` カラー出力を抑制する
* `-ofs string` セル間の区切り文字
* `-exteditor string` `Shift`+`R` で使用する外部エディター
* `-o filename` 保存時に表示されるファイル名の初期値を指定する（標準入力から読み取った場合）
* `-delimiter string` 区切り文字を指定する
* `-version` バージョンを表示して終了する

[IANA名]: https://www.iana.org/assignments/character-sets/character-sets.xhtml

### 改行コード

デフォルトでは、エディターは入力ファイルから改行コードを検出します。
入力データが与えられなかった場合、OS のデフォルト改行コードを使用しますが、
これらのオプションで変更可能です。

* `-lf` 新規追加行に対する改行コードとして LF(`\n`) を使用します
* `-crlf` 新規追加行に対する改行コードとして CRLF(`\r\n`) を使用します

これらのオプションは排他で、同時に使用するとエラーになります。

キーバインド
-----------

* カーソル移動
    * `h`, `←`,`Shift`+`TAB` (左)
    * `j`, `Ctrl`+`N`, `↓`,`Enter` (下)
    * `k`, `Ctrl`+`P`, `↑` (上)
    * `l`, `→`,`TAB` (右)
    * `<`, `gg` (ファイル先頭)
    * `>`, `G` (ファイル末尾)
    * `0`, `^`, `Ctrl`+`A` (行頭)
    * `$`, `Ctrl`+`E` (行末)
    * `PgUp`, `Ctrl`+`B` (前のページへ)
    * `PgDn`, `Ctrl`+`F` (次のページへ)
* 検索
    * `/` (キーワードを部分一致で前方検索)
    * `?` (キーワードを部分一致で後方検索)
    * `n` (次検索)
    * `N` (逆検索)
    * `*` (現在のセルの内容と完全一致する次のセルを検索)
    * `#` (現在のセルの内容と完全一致する前のセルを検索)
* 編集
    * `i` (現在のセルの前に新セルを挿入)
    * `a` (現在のセルの右に新セルを挿入)
    * `r`, `Meta`+`F2` (現在のセルを内蔵readlineで編集)
    * `R` (現在のセルを外部エディターで編集)
    * `x` (現在のセルを空にする)
    * `dl`, `d`+`SPACE`, `d`+`TAB`, `dv`  (現在のセルを削除して右のセルで詰める)
    * `dd`, `dr` (現在の行を削除する)
    * `dc`, `d|` (現在の列を削除する)
    * `w` (ファイルもしくは標準出力(`'-'`)に出力する)
    * `o` (現在の行の後に新しい行を追加する)
    * `O` (現在の行の前に新しい行を挿入する)
    * `I` (現在の列の前に新しい列を挿入する)
    * `A` (現在の列の後に新しい列を追加する)
    * `"` (可能であれば、二重引用符の囲む/外す)
    * `u` (現在のセルの元の値を復元する)
    * `yl`, `y`+`SPACE`, `y`+`TAB`, `yv` (現在のセルを内部クリップボードへコピー)
    * `yy`, `yr`, `Y` (現在の行を内部クリップボードへコピー)
    * `yc`, `y|` (現在の列を内部クリップボードへコピー)
    * `p` (現在のセル/列/行の直後に内部クリップボードの値をペースト)
    * `P` (現在のセル/列/行の直前に内部クリップボードの値をペースト)
    * `Meta`+`p` (現在のセル/列/行を内部クリップボードの値で上書き)
    * `s` (ヘッダーより下の行を、現在の列の値で昇順にソート)
    * `S` (ヘッダーより下の行を、現在の列の値で降順にソート)
* 表示設定
    * `L` (指定したエンコーディングでファイルを再読み込み)
    * `Ctrl`+`L` (再表示)
    * `]` (カーソルのある列の幅を広げる)
    * `[` (カーソルのある列の幅を縮める)
    * `=` (カーソルのある列の幅を最も広いセルに合わせる)
    * `Meta`+`=` (すべての列の幅を最も広いセルに合わせる)
* 終了: `q` or `Meta`+`q`

`Meta`は`Alt`+`key`もしくは、`Esc` の後に`key`を押下することを意味します。

環境変数
--------

### NO\_COLOR

環境変数 `NO_COLOR` が 1 文字以上設定されている場合、Csvi の色付け出力を無効化します。これは [NO\_COLOR](https://no-color.org) で提唱されている標準仕様に従った挙動です。

### RUNEWIDTH\_EASTASIAN

Unicode で「曖昧幅」とされる文字の表示桁数を明示的に指定します。

- 2桁幅にする場合：`set RUNEWIDTH_EASTASIAN=1`
- 1桁幅にする場合：`set RUNEWIDTH_EASTASIAN=0`（`1` 以外の任意の1文字以上で可）

### COLORFGBG

`(FG);(BG)` 形式で色が定義されている場合、前景色の値が背景色より小さいとき、白背景を前提とした配色（`-rv` オプション相当）を自動的に使用します。

なお、Csvi は通常、端末のデフォルト色を示すエスケープコード `ESC[39m` および `ESC[49m` を使用します。そのため、`(FG);(BG)` で指定された色そのものを直接採用するわけではありません。この設定は主に、灰色背景行の濃淡を白寄り・黒寄りのどちらにするかの判定に用いられます。

### GOREADLINESKK

環境変数 `GOREADLINESKK` に辞書ファイルを指定すると、[go-readline-skk] を利用した内蔵 SKK かな漢字変換[^SKK]が有効になります。

- **Windows**
  - `set GOREADLINESKK=SYSTEMJISYOPATH1;SYSTEMJISYOPATH2...;user=USERJISYOPATH`
  - 例:
    `set GOREADLINESKK=~/Share/Etc/SKK-JISYO.L;~/Share/Etc/SKK-JISYO.emoji;user=~/.go-skk-jisyo`
- **Linux**
  - `export GOREADLINESKK=SYSTEMJISYOPATH1:SYSTEMJISYOPATH2...:user=USERJISYOPATH`

（注）`~` は Windows の `cmd.exe` 上でもアプリ側で `%USERPROFILE%` に自動展開されます。

[^SKK]: Simple Kana to Kanji conversion program. One of the Japanese input method editors.

[go-readline-skk]: https://github.com/nyaosorg/go-readline-skk

Use as a package
----------------

```examples/example.go
package main

import (
    "fmt"
    "os"
    "strings"

    "github.com/mattn/go-colorable"

    "github.com/hymkor/csvi"
    "github.com/hymkor/csvi/uncsv"
)

func main() {
    source := `A,B,C,D
"A1","B1","C1","D1"
"A2","B2","C2","D2"`

    cfg := &csvi.Config{
        Mode: &uncsv.Mode{Comma: ','},
    }

    result, err := cfg.Edit(strings.NewReader(source), colorable.NewColorableStdout())

    if err != nil {
        fmt.Fprintln(os.Stderr, err.Error())
        os.Exit(1)
    }

    // // env GOEXPERIMENT=rangefunc go run example
    // for row := range result.Each {
    //     os.Stdout.Write(row.Rebuild(cfg.Mode))
    // }
    result.Each(func(row *uncsv.Row) bool {
        os.Stdout.Write(row.Rebuild(cfg.Mode))
        return true
    })
}
```

Changelog
---------

- [English](./CHANGELOG.md)
- [Japanese](./CHANGELOG_ja.md)

Contributing
------------

- 不具合報告や改善提案は歓迎です。言語は英語もしくは日本語の一方のみで大丈夫です。
- コード中のコメント・コミットメッセージは英文でお願いします。
- プルリクエストについて、その時点で `develop` ブランチがあるようであれば、そちらへお願いします。なければ `master` で OK です。
- コードの修正に伴って必要になってくるテストコード・ドキュメント修正があると嬉しいですが、必須とはしません。適宜こちらでフォローします。

Acknowledgements
----------------

- [sergeevabc (Aleksandr Sergeev)](https://github.com/sergeevabc)
- [kevin-gwyrdh (Kevin)](https://github.com/kevin-gwyrdh)
- [emisjerry (emisjerry)](https://github.com/emisjerry)
- [rinodrops (Rino)](https://github.com/rinodrops)
- [toolleeo](https://github.com/toolleeo)
- [wumfi](https://github.com/wumfi)
- [presianbg (Presian Yankulov)](https://github.com/presianbg)
- [gsmitheidw (Graham Smith)](https://github.com/gsmitheidw)
- [ikawaha (ikawaha)](https://github.com/ikawaha)
- [Dialga](https://github.com/Dialga)
- [naoya2k](https://github.com/naoya2k)

Author
------

- [hymkor (HAYAMA Kaoru)](https://github.com/hymkor)
