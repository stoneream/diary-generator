# diary-generator

## development

```bash
mise trust
mise install
mise run deps
mise run build
mise run test
mise run vet
```

## install

```bash
go install github.com/stoneream/diary-generator/v2@latest
```

## usage

```bash
# ベースディレクトリの作成
mkdir diary
cd diary

# テンプレートファイルの作成
touch template.md

# 初期化
# 前月以前の日記が残っている場合は、日記を作成する前に月ごとに自動でアーカイブされる
diary-generator init

# 自動アーカイブをしない場合
diary-generator init --no-auto-archive

# アーカイブ (月を指定)

diary-generator archive --target-ym 2023-01

# アーカイブ (前月以前をまとめて)

diary-generator archive --auto

# サマリ

diary-generator summary

cd archive
diary-generator summary --target-prefix diary_
```

### 自動アーカイブについて

月が変わってから最初に `init` を実行したタイミングで、前月以前の日記を `archive/YYYY-MM/` に移動します。
月末当日に実行すると最終日の日記を取りこぼすため、「翌月の最初の実行」を発火タイミングにしています。
月初に `init` を実行しなかった場合でも、次に実行したときに未アーカイブの月がまとめて処理されます。

- 対象月はファイルの frontmatter の `date` から判定します
- 当月の日記は対象外です
- `assets` ディレクトリはどの月のものか判別できないため、アーカイブ対象のうち最も新しい月に移動します

`init` を使わずに定期実行したい場合は、cron などから `diary-generator archive --auto` を実行してください。

```bash
# 毎月1日 0:05 に実行する例
5 0 1 * * cd /path/to/diary && diary-generator archive --auto
```

## download

[Releases · stoneream/diary-generator](https://github.com/stoneream/diary-generator/releases)
