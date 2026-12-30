# review

review は支援コンテキストです。Product に属するレビューを持ち、公開レビューから RatingSummary を作ります。search はその要約を読み取りモデルに載せます。

## Review

Review は Product に属します。購入した Variant は任意です。参照は内部 UUID です。

| 項目 | 内容 |
| --- | --- |
| 評価 | 1 から 5 |
| タイトル | 見出し |
| 本文 | 本文 |
| 投稿者の `external_id` | 加盟店側の投稿者 ID |
| 表示名 | 表示名 |
| 購入済みフラグ | 購入済みかどうか。加盟店が保証する |

同じ投稿者は、同じ Product に Review を 1 件だけ持てます。

レビューは加盟店のサーバが秘密APIキーで送ります。投稿者の認証は加盟店が行います。

## ReviewPolicy

ReviewPolicy は Project ごとに 1 つです。ProjectCreated が初期化します。

| 項目 | 内容 |
| --- | --- |
| 公開方法 | 自動公開、または承認してから公開 |
| 禁止語 | 含められない語 |
| 長さ制限 | タイトルと本文の長さ |

## 状態

```mermaid
stateDiagram-v2
  [*] --> pending
  pending --> published
  pending --> rejected
  published --> hidden
  hidden --> published
```

投稿直後は `pending` です。そこから `published` または `rejected` になります。`published` と `hidden` は互いに行き来できます。編集すると、ポリシーによっては `pending` に戻ります。

## RatingSummary

RatingSummary は公開中のレビューから求めます。平均、件数、ヒストグラムを持ちます。レビューのイベントで再計算し、search に渡します。

## 後回し

画像と、加盟店からの返信は後回しです。

## 現行スキャフォールド

レビューの proto、domain、テーブルはありません。
