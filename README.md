# ily.gfs.statusmotd 1.0.0

## 繁體中文

這是獨立原創的 Calagopus Panel/Wings 擴充套件。當所選伺服器處於安裝中、啟動中、停止中、離線或已停權狀態時，代理會回覆 Minecraft Java Edition 的伺服器清單查詢與登入請求。本插件支援 Calagopus `>=1.1.5`，不包含相似商業資源的程式碼、品牌或美術素材。

### 安裝 Panel 擴充套件

1. 開啟 Calagopus 管理後台的 **Admin → Extensions → Install**。
2. 上傳 `ily_gfs_statusmotd.c7s.zip`，並完成安裝與啟用。
3. 開啟擴充套件頁面，選取要監控的 Minecraft Egg，設定五種狀態的 MOTD、顯示版本與加入拒絕訊息，然後儲存。
4. 可上傳最大 1 MB 的方形 PNG 圖示；若未上傳，會使用插件內附的原創 64×64 預設圖示。
5. 在每一台適用的 Wings 節點部署下方的節點代理。只安裝 Panel 擴充套件不會接管遊戲連接埠。

所有管理 API 都需要 `extensions.manage` 權限。遠端快照 API 位於 Calagopus 既有的 `/api/remote` node-token middleware 下，使用 Wings 標準憑證：`Authorization: Bearer <token_id>.<token>`。

### 部署節點代理

#### 一般 Wings

確認本機已安裝 Docker Engine 與 Docker Compose，並讓 Wings 設定檔位於 `/etc/calagopus-wings/config.yml`。在本專案根目錄執行：

```sh
docker compose -f deploy/compose.wings.yml up -d --build
```

查看執行狀態與即時日誌：

```sh
docker compose -f deploy/compose.wings.yml ps
docker compose -f deploy/compose.wings.yml logs -f statusmotd
```

更新代理時，取得新版原始碼後重新建置：

```sh
docker compose -f deploy/compose.wings.yml up -d --build
```

#### Heavy AIO

1. 打開 `deploy/compose.heavy-aio.yml`。
2. 將 Wings `config.yml` 的唯讀掛載來源改為 Heavy AIO 主機上的實際路徑。
3. 把 `statusmotd` 服務合併至現有 Heavy AIO Compose stack，或從同一個 Compose 專案目錄啟動該檔案。
4. 保留 `network_mode: host`、`NET_ADMIN`、Docker socket 與 Wings 設定檔的唯讀掛載。

單獨啟動範例：

```sh
docker compose -f deploy/compose.heavy-aio.yml up -d --build
docker compose -f deploy/compose.heavy-aio.yml logs -f statusmotd
```

#### 執行需求與安全注意事項

- 僅支援 Linux、Docker Engine、host network、IPv4、`NET_ADMIN` 與 `iptables`。
- `/etc/calagopus-wings/config.yml` 必須以唯讀方式掛載。
- `/var/run/docker.sock` 必須以唯讀方式掛載；但 Docker socket 仍等同 root 權限，請限制可編輯 Compose 或進入容器的人員。

代理只會建立 `ILYGFS_STATUSMOTD` chain 及其兩條 jump rule。正常停止容器時，會自動移除監聽器、規則與 chain。

#### 緊急清理

若代理仍可透過 Compose 啟動，執行：

```sh
docker compose -f deploy/compose.wings.yml run --rm statusmotd cleanup
```

Heavy AIO 請改用對應的 Compose 檔案：

```sh
docker compose -f deploy/compose.heavy-aio.yml run --rm statusmotd cleanup
```

如果容器完全無法啟動，請直接在 Linux 主機執行：

```sh
while iptables -t nat -D PREROUTING -j ILYGFS_STATUSMOTD 2>/dev/null; do :; done
while iptables -t nat -D OUTPUT -j ILYGFS_STATUSMOTD 2>/dev/null; do :; done
iptables -t nat -F ILYGFS_STATUSMOTD 2>/dev/null || true
iptables -t nat -X ILYGFS_STATUSMOTD 2>/dev/null || true
```

以上命令只清理本插件建立的規則，不會刪除 Wings 或其他插件的規則。

#### 運作方式與失聯保護

代理每 2 秒向 Panel 取得一次快照，也會接收 Docker 事件以立即同步狀態。Panel 暫時失聯時，最多沿用最後一次成功快照 5 分鐘；快照過期、Docker socket 無法使用、規則無效或監聽器失敗時，代理會立即清除自己的規則並採用 fail-open，避免阻擋正常伺服器。當容器正在運行且 Minecraft 狀態探測成功時，連線會直接通過，不顯示狀態 MOTD。

### 支援範圍

版本 1 僅支援 Linux Docker/Compose Wings 上的 Minecraft Java Edition TCP 連線。所選 Egg 的全部 TCP 配置都會視為 Minecraft 端點。Windows Wings、rootless Podman、Bedrock/UDP 與 IPv6 不在本版本支援範圍內。

### 開發與驗證

```sh
# 在隔離的 Calagopus 1.1.5 原始碼中，將本專案放到 backend-extensions/ily_gfs_statusmotd
cargo test -p ily_gfs_statusmotd
pnpm --dir frontend build

cd agent
go test ./...
go vet ./...
```

`scripts/package.ps1` 會產生包含 `Metadata.toml`、`backend/` 與 `frontend/` 的可安裝壓縮檔；節點代理則由 `agent/Dockerfile` 獨立建置。

---

## English

An original Calagopus Panel/Wings extension that answers Minecraft Java server-list and login requests while selected servers are installing, starting, stopping, offline, or suspended. It targets Calagopus `>=1.1.5` and does not contain code, branding, or artwork from the similarly described commercial resource.

## Install the Panel extension

1. Open **Admin → Extensions → Install** and upload `ily_gfs_statusmotd.c7s.zip`.
2. Open the extension card, select the Minecraft Eggs to monitor, edit the five responses, and save.
3. Upload an optional square PNG (maximum 1 MB) or keep the included original 64×64 icon.
4. Deploy the agent on every applicable Wings host. The Panel extension alone does not bind game ports.

The admin endpoints require `extensions.manage`. The remote snapshot is mounted below Calagopus' existing `/api/remote` node-token middleware and accepts the standard Wings `Authorization: Bearer <token_id>.<token>` credential.

## Deploy the node agent

For a normal Wings installation, copy `deploy/compose.wings.yml` beside this source directory and run:

```sh
docker compose -f deploy/compose.wings.yml up -d --build
```

For Heavy AIO, first adjust the Wings config source path in `deploy/compose.heavy-aio.yml`, then merge the service into the existing stack or run that file from the same project directory. The agent requires:

- Linux, Docker Engine, host networking, IPv4, `NET_ADMIN`, and `iptables`.
- `/etc/calagopus-wings/config.yml` mounted read-only.
- `/var/run/docker.sock` mounted read-only. Docker socket access is still root-equivalent; restrict who can edit or exec into the container.

The agent creates only the `ILYGFS_STATUSMOTD` chain and its two jump rules. A clean shutdown removes listeners, rules, and the chain. Emergency cleanup:

```sh
docker compose -f deploy/compose.wings.yml run --rm statusmotd cleanup
```

If the container cannot start, run on the host:

```sh
while iptables -t nat -D PREROUTING -j ILYGFS_STATUSMOTD 2>/dev/null; do :; done
while iptables -t nat -D OUTPUT -j ILYGFS_STATUSMOTD 2>/dev/null; do :; done
iptables -t nat -F ILYGFS_STATUSMOTD 2>/dev/null || true
iptables -t nat -X ILYGFS_STATUSMOTD 2>/dev/null || true
```

The agent polls the Panel every 2 seconds and also wakes on Docker events. It uses the last good snapshot for at most 5 minutes. A stale snapshot, unavailable Docker socket, invalid rule, or listener failure immediately removes its own rules and fails open. A running container is passed through after a direct Minecraft status probe succeeds.

## Scope

Version 1 supports Minecraft Java Edition over TCP on Linux Docker/Compose Wings. Every TCP allocation belonging to a selected Egg is treated as Minecraft. Windows Wings, rootless Podman, Bedrock/UDP, and IPv6 are intentionally out of scope.

## Development and verification

```sh
# In an isolated Calagopus 1.1.5 checkout, place this source at backend-extensions/ily_gfs_statusmotd
cargo test -p ily_gfs_statusmotd
pnpm --dir frontend build

cd agent
go test ./...
go vet ./...
```

`scripts/package.ps1` creates the installable archive with `Metadata.toml`, `backend/`, and `frontend/`. The agent is built separately from `agent/Dockerfile`.
