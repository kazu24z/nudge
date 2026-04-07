# 曜日指定フィルター トレーサビリティマトリクス

## ユーザーストーリー → 要件

| ユーザーストーリー | 関連要件 |
|---|---|
| US-001: リマインダーに通知する曜日を指定したい | REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007 |

## 要件 → 設計決定

| 要件 | 設計決定 |
|---|---|
| REQ-001 曜日フィルタリング | scheduler の isActiveAt() に曜日チェック追加、config.ParseDays() で変換 |
| REQ-002 add -d フラグ | StringVarP + NoOptDefVal="__tui__" パターン |
| REQ-003 edit -d フラグ | Changed("days") パターン + NoOptDefVal |
| REQ-004 list 曜日表示 | テーブルに DAYS カラム追加 |
| REQ-005 config days フィールド | Reminder.Days string 型、toml omitempty |
| REQ-006 TUI 曜日選択 | charmbracelet/huh NewMultiSelect、golang.org/x/term で TTY 判定 |
| REQ-007 発火条件拡張 | active_hours AND days の複合条件 |

## 要件 → タスク

| 要件 | タスク |
|---|---|
| REQ-001 | Task 1, Task 2, Task 5, Task 6 |
| REQ-002 | Task 7, Task 8 |
| REQ-003 | Task 9, Task 10 |
| REQ-004 | Task 11, Task 12 |
| REQ-005 | Task 1, Task 2, Task 3, Task 4 |
| REQ-006 | Task 13, Task 14 |
| REQ-007 | Task 5, Task 6 |

## タスク → テスト

| タスク | テスト方法 |
|---|---|
| Task 1 (ValidateDays テスト) | テーブルドリブンテスト: 正常系・異常系・境界系 |
| Task 2 (ValidateDays 実装) | Task 1 のテストがパス |
| Task 3 (config Days テスト) | Load/Save ラウンドトリップ、デフォルト値テスト |
| Task 4 (config Days 実装) | Task 3 のテストがパス |
| Task 5 (scheduler テスト) | 曜日別発火テスト（newWithClock DI） |
| Task 6 (scheduler 実装) | Task 5 のテストがパス |
| Task 7 (add テスト) | -d フラグのパース・バリデーションテスト |
| Task 8 (add 実装) | Task 7 のテストがパス |
| Task 9 (edit テスト) | -d フラグの更新・解除・未指定テスト |
| Task 10 (edit 実装) | Task 9 のテストがパス |
| Task 11 (list テスト) | 出力に DAYS カラム含むテスト |
| Task 12 (list 実装) | Task 11 のテストがパス |
| Task 13 (TUI 実装) | go build 成功 |
| Task 14 (huh 依存) | go build 成功 |
| Task 15 (全体検証) | go vet + go test + go build 全パス |

## カバレッジ確認

| 観点 | カバー状況 |
|---|---|
| 正常系（対象曜日に通知） | REQ-001 Happy Path → Task 5/6 |
| 正常系（対象外曜日にスキップ） | REQ-001 Happy Path → Task 5/6 |
| 正常系（毎日通知 = days 空） | REQ-001 Happy Path → Task 5/6 |
| 正常系（days + active_hours AND） | REQ-001/007 Happy Path → Task 5/6 |
| 異常系（不正曜日値） | REQ-001/002/003 Error → Task 1/2, Task 7/8, Task 9/10 |
| 異常系（非 TTY で TUI 起動） | REQ-002/006 Error → Task 13 |
| 境界系（曜日境界 23:59→00:00） | REQ-001 Boundary → Task 5/6 |
| 境界系（全曜日指定 = 毎日） | REQ-001 Boundary → Task 5/6 |
| 境界系（重複曜日） | REQ-001 Error → Task 1/2 |
| 後方互換（既存 config に days なし） | REQ-005 Happy Path → Task 3/4 |
| config ラウンドトリップ | REQ-005 → Task 3/4 |
| list 表示 | REQ-004 → Task 11/12 |
| TUI プリセレクト | REQ-006 → Task 13 |
| 境界系（大文字混在入力の正規化） | REQ-002 Boundary → Task 1/2, Task 7/8 |
| 境界系（カンマフォーマット不正の寛容パース） | REQ-002 Error → Task 1/2, Task 7/8 |
| 境界系（日付跨ぎでスキップ） | REQ-001 Boundary → Task 5/6 |
| 異常系（TUI キャンセル） | REQ-006 Error → Task 13 |
| 異常系（デーモン側 fail-open） | REQ-005 Error → Task 5/6 |
| 境界系（曜日表示の月曜始まりソート） | REQ-004 Boundary → Task 11/12 |
| 非機能（TUI 操作ヒント表示） | REQ-006 NFR → Task 13 |
