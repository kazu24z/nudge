# 曜日指定フィルター デルタスペック

## ADDED Requirements

### Requirement: REQ-001 曜日指定によるリマインダーフィルタリング

スケジューラーは、リマインダーの `Days` フィールドに基づき、現在の曜日が対象曜日に含まれる場合のみ通知を発火する（SHALL）。`Days` が空の場合は毎日通知する（SHALL）。

#### Happy Path Scenarios
- 曜日判定はシステムのローカルタイムゾーンに基づく（SHALL）
- **GIVEN** リマインダーに `days = "mon,wed,fri"` が設定されている **WHEN** 月曜日に発火タイミングが来る **THEN** 通知が表示される
- **GIVEN** リマインダーに `days = "mon,wed,fri"` が設定されている **WHEN** 火曜日に発火タイミングが来る **THEN** 通知は表示されない
- **GIVEN** リマインダーに `days` が未設定（空文字） **WHEN** 任意の曜日に発火タイミングが来る **THEN** 通知が表示される（現行動作維持）
- **GIVEN** リマインダーに `days = "mon,wed,fri"` と `active_hours = "09:00-18:00"` が設定されている **WHEN** 月曜日の10:00に発火タイミングが来る **THEN** 通知が表示される（両条件を満たす）
- **GIVEN** リマインダーに `days = "mon,wed,fri"` と `active_hours = "09:00-18:00"` が設定されている **WHEN** 月曜日の20:00に発火タイミングが来る **THEN** 通知は表示されない（曜日は合致するが時間帯外）

#### Error Scenarios（必須）
- **GIVEN** リマインダーに `days = "abc"` のような不正な曜日が設定されている **WHEN** config をロードする **THEN** バリデーションエラーを返し、該当リマインダーの不正箇所を示すメッセージを出力する
- **GIVEN** リマインダーに `days = "mon,mon,fri"` のように重複した曜日が設定されている **WHEN** config をロードする **THEN** 重複を除去して正常に動作する

#### Boundary Scenarios
- **GIVEN** リマインダーに `days = "sun"` が設定されている **WHEN** 土曜日 23:59 に発火タイミングが来る **THEN** 通知は表示されない
- **GIVEN** リマインダーに `days = "sun"` が設定されている **WHEN** 日曜日 00:00 に発火タイミングが来る **THEN** 通知が表示される（active_hours の制約がなければ）
- **GIVEN** リマインダーに全7曜日が設定されている（`days = "mon,tue,wed,thu,fri,sat,sun"`） **WHEN** 任意の曜日に発火タイミングが来る **THEN** 通知が表示される（毎日と同等）
- **GIVEN** リマインダーに `days = "fri"` と `interval = "2h"` が設定されている **WHEN** 金曜日23:00に発火し、次の発火タイミングが土曜日1:00になる **THEN** 土曜日は対象外のため通知はスキップされる

### Requirement: REQ-002 CLI add コマンドの -d フラグ

`nudge add` コマンドは `-d` / `--days` フラグで曜日指定を受け付ける（SHALL）。

#### Happy Path Scenarios
- **GIVEN** ユーザーが `nudge add -m "ジム行け" -d "mon,wed,fri"` を実行する **WHEN** コマンドが完了する **THEN** `days = "mon,wed,fri"` のリマインダーが config に保存される
- **GIVEN** ユーザーが `nudge add -m "水飲め"` を実行する（-d 未指定） **WHEN** コマンドが完了する **THEN** `days = ""` のリマインダーが config に保存される（毎日通知）
- **GIVEN** ユーザーが TTY 環境で `nudge add -m "ジム行け" -d` を実行する（引数なし） **WHEN** TUI が起動する **THEN** 曜日選択チェックボックスが表示され、選択した曜日が保存される
- **GIVEN** ユーザーが `nudge add -m "test" -d "Mon,WED,fri"` を実行する **WHEN** コマンドが完了する **THEN** 大文字小文字を正規化し `days = "mon,wed,fri"` として保存される

#### Error Scenarios（必須）
- **GIVEN** ユーザーが `nudge add -m "test" -d "xyz"` を実行する **WHEN** 曜日バリデーションが実行される **THEN** エラーメッセージ `invalid day: "xyz" (valid: sun,mon,tue,wed,thu,fri,sat)` を表示し、リマインダーは保存されない
- **GIVEN** 非 TTY 環境（CI/パイプ）で `nudge add -m "test" -d` を実行する（引数なし） **WHEN** TUI 起動を試みる **THEN** エラーメッセージ `interactive mode requires a terminal; use -d 'mon,wed,fri' instead` を表示する
- **GIVEN** ユーザーが `nudge add -m "test" -d ",mon,,wed,"` を実行する **WHEN** バリデーションが実行される **THEN** 先頭・末尾・連続カンマの空要素を無視し、`days = "mon,wed"` として正常に保存される

### Requirement: REQ-003 CLI edit コマンドの -d フラグ

`nudge edit` コマンドは `-d` / `--days` フラグで曜日の変更を受け付ける（SHALL）。

#### Happy Path Scenarios
- **GIVEN** `days = "mon,wed,fri"` のリマインダーが存在する **WHEN** `nudge edit <id> -d "mon,fri"` を実行する **THEN** `days` が `"mon,fri"` に更新される
- **GIVEN** `days = "mon,wed,fri"` のリマインダーが存在する **WHEN** `nudge edit <id> -d ""` を実行する **THEN** `days` が空になり毎日通知に戻る
- **GIVEN** `days = "mon,wed,fri"` のリマインダーが存在する **WHEN** `nudge edit <id> -m "新メッセージ"` を実行する（-d 未指定） **THEN** `days` は `"mon,wed,fri"` のまま変更されない
- **GIVEN** TTY 環境で **WHEN** `nudge edit <id> -d` を実行する（引数なし） **THEN** TUI が起動し、現在の曜日設定がプリセレクトされた状態で表示される
- **GIVEN** `-d` フラグが指定されていない **WHEN** edit コマンドが実行される **THEN** `days` フィールドは変更されない（`Changed("days")` が false）
- **GIVEN** `-d ""` が指定されている **WHEN** edit コマンドが実行される **THEN** `days` を空にする（毎日通知に戻す）

#### Error Scenarios（必須）
- **GIVEN** ユーザーが `nudge edit <id> -d "invalid"` を実行する **WHEN** バリデーションが実行される **THEN** エラーメッセージを表示し、リマインダーは変更されない

### Requirement: REQ-004 CLI list コマンドの曜日表示

`nudge list` コマンドは各リマインダーの曜日設定を表示する（SHALL）。

#### Happy Path Scenarios
- **GIVEN** `days = "mon,wed,fri"` のリマインダーが存在する **WHEN** `nudge list` を実行する **THEN** 出力に `Mon,Wed,Fri` が含まれる
- **GIVEN** `days = ""` のリマインダーが存在する **WHEN** `nudge list` を実行する **THEN** 曜日カラムに `-`（または空）が表示される（毎日の意味）

#### Error Scenarios（必須）
- **GIVEN** リマインダーが0件 **WHEN** `nudge list` を実行する **THEN** 既存の動作と同様に空のリストまたはメッセージを表示する（曜日カラム追加により既存動作が壊れない）

#### Boundary Scenarios
- **GIVEN** `days = "fri,mon,wed"` のリマインダーが存在する **WHEN** `nudge list` を実行する **THEN** 曜日は `Mon,Wed,Fri` の順（月曜始まりでソート）で表示される

### Requirement: REQ-005 config.toml の days フィールド

config.toml のリマインダー定義に `days` フィールドを追加する（SHALL）。既存の config.toml に `days` フィールドがない場合、デフォルト値（空文字 = 毎日）として扱う（SHALL）。

#### Happy Path Scenarios
- **GIVEN** `days = "mon,wed,fri"` を含む config.toml **WHEN** `config.Load()` を呼ぶ **THEN** `Reminder.Days` に `"mon,wed,fri"` がセットされる
- **GIVEN** `days` フィールドがない既存の config.toml **WHEN** `config.Load()` を呼ぶ **THEN** `Reminder.Days` は空文字（毎日通知）として扱われる
- **GIVEN** `days = "mon,wed,fri"` のリマインダー **WHEN** `config.Save()` を呼ぶ **THEN** config.toml に `days = "mon,wed,fri"` が書き出される
- **GIVEN** `days = ""` のリマインダー **WHEN** `config.Save()` を呼ぶ **THEN** config.toml に `days` フィールドは書き出されない（空の場合はフィールド自体を省略）

#### Error Scenarios（必須）
- **GIVEN** config.toml に `days = 123`（型違い）が記載されている **WHEN** `config.Load()` を呼ぶ **THEN** TOML デコードエラーが発生する
- **GIVEN** config.toml に `days = "abc"` が手動入力されている **WHEN** デーモンが設定をロードする **THEN** バリデーション警告をログに出力し、該当リマインダーは毎日通知として扱う（fail-open）

### Requirement: REQ-006 TUI 曜日選択 UI

`-d` フラグが引数なしで指定された場合、インタラクティブな曜日選択 UI を表示する（SHALL）。

#### Happy Path Scenarios
- **GIVEN** TTY 環境で `-d` が引数なしで指定される **WHEN** TUI が起動する **THEN** 月〜日の7つのチェックボックスが表示され、スペースキーで選択/解除、Enter で確定できる
- **GIVEN** edit コマンドで既に `days = "mon,fri"` が設定されているリマインダー **WHEN** TUI が起動する **THEN** Mon と Fri がプリセレクトされた状態で表示される
- **GIVEN** TUI で何も選択せずに Enter を押す **WHEN** 確定される **THEN** 空（毎日通知）として扱われる

#### Error Scenarios（必須）
- **GIVEN** 非 TTY 環境 **WHEN** TUI 起動が試みられる **THEN** エラーメッセージを表示し、`-d 'mon,wed,fri'` 形式での指定を促す
- **GIVEN** TTY 環境で TUI が起動している **WHEN** ユーザーが Esc または Ctrl+C を押す **THEN** リマインダーは保存/変更されず、操作がキャンセルされる

#### Non-Functional Requirements
- **ACCESSIBILITY**: TUI 表示時に操作方法のヒント（スペース: 選択/解除、Enter: 確定、Esc: キャンセル）を表示する（SHALL）

## MODIFIED Requirements

### Requirement: REQ-007 スケジューラーの発火条件拡張
**変更理由**: 既存の active_hours チェックに加え、曜日チェックを追加する

#### Happy Path Scenarios
- **GIVEN** リマインダーに `days` と `active_hours` の両方が設定されている **WHEN** 発火タイミングが来る **THEN** 曜日チェック AND 時間帯チェックの両方を満たす場合のみ通知する

#### Error Scenarios（必須）
- **GIVEN** `days` が設定されているが `active_hours` が未設定のリマインダー **WHEN** 対象曜日に発火タイミングが来る **THEN** 時間帯制限なく通知する（曜日のみチェック）
