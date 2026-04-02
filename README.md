# nudge

PCで常駐する軽量ヘルスリマインダー。定期的に通知を表示し、必要に応じて確認するまで最前面に居座る。

Mac + Ubuntu 対応。

## インストール

Go 1.21 以上が必要です。

```bash
go install github.com/kazu24z/nudge/cmd/nudge@latest
go install github.com/kazu24z/nudge/cmd/nudged@latest
```

インストール後、OS 起動時に自動起動するよう設定します。

```bash
nudge install
```

## アンインストール

```bash
nudge uninstall
sudo rm $(which nudge) $(which nudged)
```

## 機能

- リマインダーの定期通知（間隔はリマインダーごとに設定）
- **ブロックモード**: 「Done」を押すまで最前面ウィンドウが消えない
- 通知する時間帯の指定（例: 平日業務時間のみ）
- 全通知の一時停止 / 再開
- OS 自動起動（Mac: launchd / Ubuntu: systemd）

## 使い方

### リマインダーの追加

```bash
# 1時間ごとに「水飲め」を通知（ブロックモードあり、9〜18時のみ）
nudge add -m "水飲め" -i 1h -b -a "09:00-18:00"

# 30分ごとに通知（ブロックなし、常時）
nudge add -m "背筋を伸ばせ" -i 30m
```

| フラグ | 説明 | デフォルト |
|---|---|---|
| `-m`, `--message` | 通知メッセージ（必須） | - |
| `-i`, `--interval` | 通知間隔（例: `30m`, `1h`, `2h`） | `1h` |
| `-b`, `--block` | ブロックモード（Done を押すまで消えない） | off |
| `-a`, `--active-hours` | 通知する時間帯（例: `09:00-18:00`）| 常時 |

### リマインダーの管理

```bash
# 一覧表示
nudge list

# 編集（IDは list で確認）。指定したフラグのみ更新、未指定は現在値を維持
nudge edit <id> -i 30m
nudge edit <id> -m "新しいメッセージ" --block=false

# 削除
nudge remove <id>
```

### デーモンの操作

```bash
# 起動
nudge start

# 停止
nudge stop

# 一時停止 / 再開
nudge pause
nudge resume

# 状態確認
nudge status
```

### 設定ファイルを直接編集する

設定は `~/.config/nudge/config.toml` に保存されています。直接編集した後は `nudge stop && nudge start` で反映されます。

```toml
paused = false
default_active_hours = "09:00-18:00"

[[reminders]]
id = "a1b2c3d4"
message = "水飲め"
interval = "1h"
block = true
active_hours = "09:00-18:00"

[[reminders]]
id = "e5f6g7h8"
message = "背筋を伸ばせ"
interval = "30m"
block = false
active_hours = ""
```

## エイリアス

コマンドを短縮したい場合はシェルの設定ファイル（`~/.zshrc` や `~/.bashrc`）に追加してください：

```bash
echo "alias ndg='nudge'" >> ~/.zshrc  # zsh の場合
echo "alias ndg='nudge'" >> ~/.bashrc # bash の場合
```

## 開発

```bash
git clone https://github.com/kazu24z/nudge
cd nudge

# ビルド
go build ./cmd/nudge ./cmd/nudged

# テスト
go test ./...
```
