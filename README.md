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

# 初期化 (前月以前の日記は自動でアーカイブされる)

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

## download

[Releases · stoneream/diary-generator](https://github.com/stoneream/diary-generator/releases)
