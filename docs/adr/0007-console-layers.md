# console も薄い 4 層にする

## ステータス

採用

## 背景

商品下書きの検証と作成手順を、画面から独立して試したいです。

## 決定

console は domain、usecase、presentation、repository に分けます。組み立ては app が行います。backend と同じ儀式は置きません。

## 捨てた案

コンポーネントから Orval を直接呼ぶ案は捨てました。作成手順のテストが画面に縛られます。backend と同じ interface ファイル分割も捨てました。画面が小さいうちは過剰です。
