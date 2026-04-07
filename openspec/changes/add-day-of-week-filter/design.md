# 曜日指定フィルター 技術設計

## 概要

リマインダーごとに通知する曜日を指定できる機能を追加する。CLI フラグ `-d` / `--days` で曜日をカンマ区切り指定、または引数なしで TUI 選択を起動する。スケジューラーは発火時に曜日チェックを行い、対象外の曜日では通知をスキップする。

## リサーチサマリー

### 公式ドキュメントからの知見

- **cobra/pflag**: `NoOptDefVal` で引数なし時のデフォルト値設定が可能。ただし `StringSliceVarP` との組み合わせに注意。`cmd.Flags().Changed()` パターンの方がプロジェクトの既存パターン（edit.go の block フラグ）と一致する
- **BurntSushi/toml v1.6.0**: 未知フィールドはゼロ値になるため、既存 config.toml に `days` がなくても後方互換性あり。`omitempty` タグをサポート
- **charmbracelet/huh**: bubbletea ベースのフォームライブラリ。`huh.NewMultiSelect()` で曜日チェックボックスを簡潔に実装可能
- **time.Weekday**: Sunday=0 〜 Saturday=6。`String()` は "Sunday" 等を返す。逆変換（文字列→Weekday）は標準ライブラリにないため自前実装が必要

### Web検索からの知見

- **TUI ライブラリ**: `charmbracelet/huh` 推奨。`AlecAivazis/survey` は 2023年にアーカイブ済み。`manifoldco/promptui` は複数選択非対応
- **TTY 判定**: `golang.org/x/term` の `IsTerminal()` を使用。非 TTY 環境では TUI を起動せずエラーメッセージを表示
- **NoOptDefVal の落とし穴**: `-d mon,wed` のスペース区切りで意図しない挙動の可能性あり。`Changed()` + 値チェックの方が安全

### コードベース分析

- **既存パターン**: `ActiveHours` フィールド（string 型、config/scheduler 両方で使用）が `Days` の完全な先例
- **フラグ追加**: `StringVarP` + options 構造体パターン（add.go, edit.go）
- **Changed() パターン**: edit.go で `cmd.Flags().Changed("block")` を使用中。`days` でも同じパターンを採用可能
- **スケジューラー**: `tryFire()` → `isActiveAt()` のフィルタリングパターンに曜日チェックを追加
- **テスト DI**: `newWithClock()` で時刻注入可能。曜日テストでも同じパターンを使用
- **TUI 依存**: 未導入。`charmbracelet/huh` の新規追加が必要
- **NoOptDefVal**: プロジェクト内に先例なし

### 過去の学び

該当なし（docs/compound/ 未作成）

## 技術的アプローチ

### データモデル

`Days` フィールドは `string` 型（カンマ区切り）で保持する。既存の `ActiveHours` と同じパターン。

```go
// internal/config/config.go
type Reminder struct {
    ID          string
    Message     string
    Interval    time.Duration
    Block       bool
    ActiveHours string
    Days        string // "mon,wed,fri" or "" (every day)
}
```

### config.toml 形式

```toml
[[reminders]]
id = "a1b2c3d4"
message = "ジム行け"
interval = "2h"
block = false
active_hours = "09:00-18:00"
days = "mon,wed,fri"
```

`days` が空文字または未指定の場合は毎日通知。`omitempty` で空の場合は TOML に書き出さない。

### バリデーション

`ValidateDays(days string) error` を `config` パッケージに追加。既存の `ValidateActiveHours()` と同じパターン。

- 空文字は有効（毎日）
- 各曜日は `sun,mon,tue,wed,thu,fri,sat` のいずれか
- 重複は除去して正常処理
- 不正な値はエラー

### 曜日パースユーティリティ

`config` パッケージに以下を追加:
- `ParseDays(s string) ([]time.Weekday, error)` — "mon,wed,fri" → []time.Weekday
- `FormatDays(days []time.Weekday) string` — []time.Weekday → "mon,wed,fri"

### スケジューラー変更

`isActiveAt()` に曜日チェックを追加。既存の active_hours チェックと AND 条件で結合。

### CLI フラグ設計

`-d` / `--days` フラグを `StringVarP` で追加。`NoOptDefVal = "__tui__"` を設定し、引数なし時に TUI 起動のシグナルとする。

```
-d "mon,wed,fri"  → opts.days = "mon,wed,fri" → パース・保存
-d                 → opts.days = "__tui__"     → TUI起動
(未指定)           → Changed() = false          → デフォルト動作
```

### TUI 実装

`charmbracelet/huh` の `NewMultiSelect` を使用。TTY 判定は `golang.org/x/term` の `IsTerminal()` で行う。

TUI ロジックは `cmd/nudge/daypicker.go` に配置。

### 新規依存

- `github.com/charmbracelet/huh` — TUI フォームライブラリ
- `golang.org/x/term` — TTY 判定（huh の推移的依存として自動導入される可能性あり）

## 受入テスト計画

### US-001: リマインダーに通知する曜日を指定したい
- **テストレベル**: L1 (Unit) + L3 (Acceptance)
- **GIVEN** `days = "mon,wed,fri"` のリマインダー **WHEN** 月曜日に発火タイミングが来る **THEN** 通知が表示される
- **GIVEN** `days = "mon,wed,fri"` のリマインダー **WHEN** 火曜日に発火タイミングが来る **THEN** 通知は表示されない
- **GIVEN** `days` 未設定のリマインダー **WHEN** 任意の曜日に発火タイミングが来る **THEN** 通知が表示される

### US-001: エラー系・境界系シナリオ
- **テストレベル**: L1 (Unit)
- **GIVEN** `days = "xyz"` を指定 **WHEN** add コマンド実行 **THEN** バリデーションエラーが表示される
- **GIVEN** `days = "fri"` で `interval = "2h"` **WHEN** 金曜23:00に発火後、次の発火が土曜1:00 **THEN** 土曜は対象外のためスキップされる
- **GIVEN** 非 TTY 環境で `-d` 引数なし **WHEN** TUI 起動試行 **THEN** エラーメッセージが表示される

## リスクと注意点

- **huh のバージョン安定性**: huh は bubbletea v1.x ベースだが、API が安定版に達していない可能性あり（v0.6.x）。go.sum でバージョンを固定すること
- **NoOptDefVal の初採用**: プロジェクト内に先例がないため、今後のフラグ設計の前例となる。ドキュメントコメントで意図を明記すること
- **TTY 依存**: TUI は TTY 環境でのみ動作。CI やパイプ環境では明確なエラーメッセージが必要
