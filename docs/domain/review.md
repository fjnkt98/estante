# review

review は支援コンテキストです。Product に属するレビューを持ち、公開レビューから RatingSummary を作ります。search はその要約を読み取りモデルに載せます。

## Review

Review は Product に属します。購入した Variant は任意です。

| 項目 | 内容 |
| --- | --- |
| rating | 1 から 5 |
| title | 見出し |
| body | 本文 |
| reviewer `external_id` | 投稿者の商人側 ID |
| display name | 表示名 |
| verified-purchase | 購入済みかどうか。真偽は商人が保証する |

同じ reviewer は、同じ Product に Review を 1 件だけ持てます。

## ReviewPolicy

ReviewPolicy は Project ごとに 1 つです。

| 項目 | 内容 |
| --- | --- |
| 公開方法 | 自動公開、または承認してから公開 |
| banned words | 禁止語 |
| 長さ制限 | title と body の長さ |

## 状態

```mermaid
stateDiagram-v2
  [*] --> pending
  pending --> published
  pending --> rejected
  published --> hidden
  hidden --> published
```

投稿直後は `pending` です。そこから `published` または `rejected` になります。`published` と `hidden` は互いに行き来できます。編集すると、ポリシーによっては `pending` に戻ります。どの編集が戻すかは未決です。

## RatingSummary

RatingSummary は公開中のレビューから導出します。平均、件数、ヒストグラムを持ちます。レビューのイベントで再計算し、search に渡します。

## 後回し

画像と、商人からの返信は後回しです。

## 現行スキャフォールド

レビューの proto、domain、テーブルはありません。
