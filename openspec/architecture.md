# nudge アーキテクチャ (C4)

## Context 図

```
[ユーザー] --nudge CLI 使用--> [nudge CLI (cmd/nudge)]
[ユーザー] --通知確認 (Done ボタン)--> [nudge Daemon (cmd/nudged)]
[nudge Daemon] --通知ウィンドウ表示--> [ユーザー]
[nudge CLI] --設定読み書き--> [~/.config/nudge/config.toml]
[nudge Daemon] --設定読み込み--> [~/.config/nudge/config.toml]
[nudge CLI] --IPC コマンド送信--> [nudge Daemon]
[nudge CLI install] --自動起動設定--> [OS (launchd / systemd)]
[OS] --プロセス自動起動--> [nudge Daemon]
```

## Container 図

```
[cmd/nudge] — CLI エントリポイント
  サブコマンド:
  - add:     リマインダー追加（--message, --interval, --block, --active-hours）
  - remove:  リマインダー削除（ID 指定）
  - list:    リマインダー一覧表示
  - start:   nudged デーモンをバックグラウンド起動
  - stop:    IPC 経由でデーモン停止
  - pause:   IPC 経由で全通知を一時停止
  - resume:  IPC 経由で全通知を再開
  - status:  IPC 経由でデーモン状態を表示
  - install: OS 自動起動設定（Mac: launchd plist / Ubuntu: systemd unit）
  - uninstall: OS 自動起動解除

[cmd/nudged] — デーモン エントリポイント
  - Scheduler を起動（リマインダー発火時に notify.Show を呼ぶ）
  - IPC サーバーを起動（Unix socket）
  - SIGTERM / SIGINT でグレースフルシャットダウン
  - IPC コマンドハンドリング (pause/resume/reload/status/stop)

[internal/config] — 設定ファイル管理
  - Load() / Save() で ~/.config/nudge/config.toml を読み書き
  - Reminder{ID, Message, Interval, Block, ActiveHours}
  - Config{Paused, DefaultActiveHours, Reminders}
  - ValidateActiveHours() で "HH:MM-HH:MM" フォーマット検証

[internal/scheduler] — スケジューラー
  - New(cfg, fireFunc) でリマインダーごとのタイマーを管理
  - Start(ctx) / Reload(cfg) で制御
  - Config.Paused チェック + active_hours 範囲チェック

[internal/notify] — 通知ウィンドウ
  - Show(message, blockMode) — プラットフォーム対応
  - Mac (darwin): osascript（block=dialog / non-block=notification）
  - Ubuntu (linux): zenity / notify-send

[internal/ipc] — デーモン-CLI 間通信
  - Unix socket (~/.config/nudge/nudge.sock) 経由の JSON メッセージング
  - ListenAndServe(ctx, socketPath, handler) — サーバー側
  - Send(socketPath, cmd) — クライアント側
  - コマンド: pause / resume / reload / status / stop

[~/.config/nudge/] — 設定ディレクトリ
  - config.toml: リマインダー定義、グローバル設定
  - nudge.sock: CLI-デーモン間 IPC Unix ソケット
```

## ディレクトリ構成

```
health-notify/
├── cmd/
│   ├── nudge/          # CLI (add, remove, list, start, stop, pause, resume, status, install, uninstall)
│   └── nudged/         # デーモン本体
├── internal/
│   ├── config/         # config.toml 読み書き
│   ├── scheduler/      # タイマー管理
│   ├── notify/         # 通知ウィンドウ (darwin/linux)
│   └── ipc/            # Unix socket IPC
├── go.mod
└── go.sum
```
