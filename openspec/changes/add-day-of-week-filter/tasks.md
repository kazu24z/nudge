# 曜日指定フィルター タスクリスト

## テスト戦略

### L1: Unit テスト
- ユニットテスト: `ValidateDays()`, `ParseDays()`, `FormatDays()`, config Load/Save の Days ラウンドトリップ、スケジューラーの曜日フィルタリング、CLI フラグのパース
- 静的解析: `go vet ./...`
- ビルド検証: `go build ./cmd/nudge ./cmd/nudged`

### L2: Integration テスト
- L2 対象なし（外部依存がないためユニットテストで十分）

### L3: Acceptance テスト
- 受入テスト: 実機で曜日指定リマインダーが対象曜日にのみ通知されることを確認（手動）

## タスク

### Task 1: ValidateDays テスト追加（推定: 3分）
- **対象ファイル**: `internal/config/config_test.go`（既存）
- **やること**: `ValidateDays()` のテーブルドリブンテストを追加。正常系（"mon,wed,fri"、空文字、全曜日）、異常系（"xyz"、"abc,mon"）、境界系（重複 "mon,mon"、大文字混在 "Mon,WED"、カンマフォーマット不正 ",mon,,wed," の寛容パース）
- **検証方法**: `go test ./internal/config/...`
- **関連要件**: REQ-001, REQ-005
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-001`, `specs/day-of-week-filter/delta-spec.md#REQ-005`
- **依存**: なし

### Task 2: ValidateDays・ParseDays・FormatDays 実装（推定: 4分）
- **対象ファイル**: `internal/config/config.go`（既存）
- **やること**: `ValidateDays(days string) error` を追加（ValidateActiveHours パターン踏襲）。`ParseDays(s string) ([]time.Weekday, error)` と `FormatDays(days []time.Weekday) string` ヘルパーを追加。dayMap による文字列⇔Weekday 変換。重複除去。大文字小文字を正規化
- **検証方法**: `go test ./internal/config/...`
- **関連要件**: REQ-001, REQ-005
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-001`, `specs/day-of-week-filter/delta-spec.md#REQ-005`
- **依存**: Task 1

### Task 3: config Days フィールド テスト追加（推定: 3分）
- **対象ファイル**: `internal/config/config_test.go`（既存）
- **やること**: Reminder 構造体の Days フィールドの Load/Save ラウンドトリップテスト追加。既存 config.toml に days がない場合のデフォルト値（空文字）テスト。days 付きの Save → Load の往復テスト
- **検証方法**: `go test ./internal/config/...`
- **関連要件**: REQ-005
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-005`
- **依存**: Task 1

### Task 4: config Days フィールド実装（推定: 3分）
- **対象ファイル**: `internal/config/config.go`（既存）
- **やること**: `Reminder` 構造体に `Days string` フィールド追加。`tomlReminder` に `Days string \`toml:"days,omitempty"\`` 追加。`Load()` と `Save()` のマッピングに Days を追加
- **検証方法**: `go test ./internal/config/...`
- **関連要件**: REQ-005
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-005`
- **依存**: Task 2, Task 3

### Task 5: スケジューラー曜日フィルタリング テスト追加（推定: 4分）
- **対象ファイル**: `internal/scheduler/scheduler_test.go`（既存）
- **やること**: 曜日フィルタリングのテスト追加。対象曜日に発火する、対象外曜日に発火しない、days 空で毎日発火する、days + active_hours の AND 条件、日付跨ぎ（金曜23:00発火→土曜1:00はスキップ）。`newWithClock()` で固定時刻を注入
- **検証方法**: `go test ./internal/scheduler/...`
- **関連要件**: REQ-001, REQ-007
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-001`, `specs/day-of-week-filter/delta-spec.md#REQ-007`
- **依存**: Task 4

### Task 6: スケジューラー曜日フィルタリング実装（推定: 3分）
- **対象ファイル**: `internal/scheduler/scheduler.go`（既存）
- **やること**: `isActiveAt()` または新規 `isActiveDay()` 関数に曜日チェックを追加。`config.ParseDays()` で曜日リストを取得し、`now.Weekday()` と比較。既存の active_hours チェックと AND 条件
- **検証方法**: `go test ./internal/scheduler/...`
- **関連要件**: REQ-001, REQ-007
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-001`, `specs/day-of-week-filter/delta-spec.md#REQ-007`
- **依存**: Task 5

### Task 7: add コマンド -d フラグ テスト追加（推定: 3分）
- **対象ファイル**: `cmd/nudge/commands_test.go`（既存）
- **やること**: `nudge add -m "test" -d "mon,wed,fri"` のテスト追加。-d 未指定で days 空のテスト。-d に不正値を指定してエラーになるテスト
- **検証方法**: `go test ./cmd/nudge/...`
- **関連要件**: REQ-002
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-002`
- **依存**: Task 4

### Task 8: add コマンド -d フラグ実装（推定: 4分）
- **対象ファイル**: `cmd/nudge/add.go`（既存）
- **やること**: `addOptions` に `days string` 追加。`-d` / `--days` フラグを `StringVarP` で追加。`NoOptDefVal = "__tui__"` を設定。`defaultAddRun` で days が `"__tui__"` なら TUI 起動、それ以外なら `ValidateDays()` でバリデーション後に保存
- **検証方法**: `go test ./cmd/nudge/...`
- **関連要件**: REQ-002
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-002`
- **依存**: Task 7

### Task 9: edit コマンド -d フラグ テスト追加（推定: 3分）
- **対象ファイル**: `cmd/nudge/edit_test.go`（既存）
- **やること**: `-d "mon,fri"` で曜日更新テスト。`-d ""` で毎日に戻すテスト。-d 未指定で曜日が変更されないテスト。-d に不正値のエラーテスト
- **検証方法**: `go test ./cmd/nudge/...`
- **関連要件**: REQ-003
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-003`
- **依存**: Task 4

### Task 10: edit コマンド -d フラグ実装（推定: 3分）
- **対象ファイル**: `cmd/nudge/edit.go`（既存）
- **やること**: `editOptions` に `days string` 追加。`-d` / `--days` フラグ追加（NoOptDefVal 同様）。`runEdit` で `Changed("days")` チェック: 未指定→変更なし、`"__tui__"`→TUI起動、`""`→毎日に戻す、それ以外→バリデーション後に更新
- **検証方法**: `go test ./cmd/nudge/...`
- **関連要件**: REQ-003
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-003`
- **依存**: Task 9

### Task 11: list コマンド曜日表示 テスト追加（推定: 2分）
- **対象ファイル**: `cmd/nudge/commands_test.go`（既存）
- **やること**: `nudge list` 出力に曜日カラムが含まれるテスト。days 設定ありと未設定の表示確認
- **検証方法**: `go test ./cmd/nudge/...`
- **関連要件**: REQ-004
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-004`
- **依存**: Task 4

### Task 12: list コマンド曜日表示実装（推定: 2分）
- **対象ファイル**: `cmd/nudge/list.go`（既存）
- **やること**: テーブルヘッダーに `DAYS` カラム追加。フォーマット文字列に days 表示追加。days が空の場合は `-` を表示
- **検証方法**: `go test ./cmd/nudge/...`
- **関連要件**: REQ-004
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-004`
- **依存**: Task 11

### Task 13: TUI 曜日選択 UI 実装（推定: 5分）
- **対象ファイル**: `cmd/nudge/daypicker.go`（新規）
- **やること**: `charmbracelet/huh` の `NewMultiSelect` で曜日チェックボックス UI を実装。`pickDays(preselected []string) (string, error)` 関数を公開。`golang.org/x/term` で TTY 判定し、非 TTY ではエラーを返す。edit 時の既存選択をプリセレクト対応
- **検証方法**: `go build ./cmd/nudge` で TUI 統合がビルドできることを確認
- **関連要件**: REQ-006
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-006`
- **依存**: Task 8, Task 10

### Task 14: huh 依存追加（推定: 2分）
- **対象ファイル**: `go.mod`, `go.sum`
- **やること**: `go get github.com/charmbracelet/huh` で依存追加
- **検証方法**: `go build ./cmd/nudge ./cmd/nudged`
- **関連要件**: REQ-006
- **関連スペック**: `specs/day-of-week-filter/delta-spec.md#REQ-006`
- **依存**: なし（Task 13 の前に実行）

### Task 15: 全体ビルド・テスト検証（推定: 2分）
- **対象ファイル**: プロジェクト全体
- **やること**: `go vet ./...` + `go test ./...` + `go build ./cmd/nudge ./cmd/nudged` で全体の健全性を確認
- **検証方法**: 全コマンドがエラーなく完了すること
- **関連要件**: REQ-001 〜 REQ-007
- **関連スペック**: 全体
- **依存**: Task 1 〜 Task 14
