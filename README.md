# go-db
## 概要
主にgoによるDBレイヤ実装に関する振り返り、追加調査など

## 目的
goによるDBレイヤ実装にあたり、軽い理解はありつつも適切な実装をとれた気がしていないため、
改めてDBレイヤのみに着目して振り返りと部分的に疑問が残っていた観点の解消などを図る

主に以下のテーマについての振り返りと追加調査を進める
- DBレイヤとUsecaseレイヤにおける適切な責務分離
- トランザクションの取り扱い
- UoWパターンの導入
- CQRSによるWrite・Readの分離検討

## DB設計
注文`Order` + 在庫`Inventory` + 決済ログ`Payment` による
一般的なECサイトにおけるドメインで想定されるテーブル群をベースに考える
トランザクションの適切な考慮が必要

### テーブル定義
#### `orders`
- 1注文に複数明細
- 状態遷移（`draft` -> `confirmed` -> `cancelled`など）

| カラム | 型 | 備考 |
| --- | --- | --- |
| id | UUID | PK |
| customer_id | UUID | 顧客ID。`idx_orders_customer`で検索最適化 |
| status | VARCHAR(20) | 受注の状態。`idx_orders_status`で状態検索 |
| total_amount | INT | 税込の受注金額 |
| created_at | DATETIME(6) | 受注記録作成日時 |
| updated_at | DATETIME(6) | 最終更新日時 |

#### `order_items`

| カラム | 型 | 備考 |
| --- | --- | --- |
| id | UUID | PK |
| order_id | UUID | 親注文。`orders.id`を参照し削除時は連鎖削除 |
| product_id | UUID | 対象商品 |
| unit_price | INT | 受注時点の単価 |
| quantity | INT | 注文数量 |
| created_at | DATETIME(6) | 明細作成日時 |

`idx_items_order`で注文別の明細参照を高速化。

#### `products`
| カラム | 型 | 備考 |
| --- | --- | --- |
| id | UUID | PK |
| name | VARCHAR(100) | 商品名 |
| price | INT | 現行価格 |
| is_active | TINYINT(1) | 販売可否。`idx_products_active`で稼働中抽出 |
| created_at | DATETIME(6) | 作成日時 |
| updated_at | DATETIME(6) | 更新日時 |

#### `inventory`
- 在庫引当の更新でトランザクション考慮が必要

| カラム | 型 | 備考 |
| --- | --- | --- |
| product_id | UUID | PK。`products.id`を参照 |
| total_qty | INT | 倉庫在庫総量 |
| reserved_qty | INT | 受注により引当済み数量 |
| updated_at | DATETIME(6) | 最終更新日時 |

#### `payments`
- `idempotency_key`: 外部決済結果を冪等に扱うための情報

| カラム | 型 | 備考 |
| --- | --- | --- |
| id | UUID | PK |
| order_id | UUID | `orders.id`を参照 |
| amount | INT | 決済金額 |
| status | VARCHAR(20) | 決済の状態 |
| idempotency_key | VARCHAR(64) | 冪等制御用キー。ユニーク制約付き |
| processed_at | DATETIME(6) NULL | 処理完了日時 |
| created_at | DATETIME(6) | レコード作成日時 |

### ユースケース
- 注文処理
`orders`, `order_items`を作成->`inventory.reserved_qty`の更新

- 注文キャンセル
`orders.cancelled`へ更新して`reserved`を戻す

- 決済完了の記録
`payment`の更新->`orders`を決済完了状態に更新

などが思いつくが、この他実装時に思いつくユースケースがあれば都度追加検討