export type Language = 'en' | 'zh-TW';

const copy = {
  en: {
    title: 'Status MOTD', subtitle: 'Show a useful Minecraft server-list response while a managed server cannot accept players.',
    language: 'Language', eggs: 'Monitored Minecraft Eggs', eggsHelp: 'Every TCP allocation belonging to a selected Egg is treated as a Minecraft endpoint.',
    status: 'Status response', enabled: 'Intercept this state', motd: 'Server-list MOTD', version: 'Displayed version', reject: 'Connection rejection message',
    icon: 'Server icon', iconHelp: 'Square PNG, at most 1 MB. It is normalized to 64×64.', upload: 'Upload PNG', remove: 'Use default icon',
    deploy: 'Node agent required', deployHelp: 'Deploy the included Go agent on each Wings host with host networking, read-only Wings config and Docker socket, plus NET_ADMIN. The agent fails open after five minutes without Panel data.',
    reset: 'Reset this status', resetAll: 'Restore all defaults', save: 'Save settings', saved: 'Status MOTD settings saved.', defaultsNote: 'Reset changes remain local until you save.',
    loading: 'Loading settings…', installing: 'Installing', starting: 'Starting', stopping: 'Stopping', offline: 'Offline', suspended: 'Suspended', iconUploaded: 'Icon uploaded.', iconRemoved: 'Default icon restored.',
  },
  'zh-TW': {
    title: '狀態 MOTD', subtitle: '當受管理的伺服器無法接受玩家時，在 Minecraft 伺服器清單顯示清楚的狀態。',
    language: '語言', eggs: '監控的 Minecraft Egg', eggsHelp: '所選 Egg 的每個 TCP 配置都會視為 Minecraft 端點。',
    status: '狀態回應', enabled: '攔截此狀態', motd: '伺服器清單 MOTD', version: '顯示版本', reject: '加入拒絕訊息',
    icon: '伺服器圖示', iconHelp: '方形 PNG，最大 1 MB；上傳後正規化為 64×64。', upload: '上傳 PNG', remove: '使用預設圖示',
    deploy: '需要節點代理', deployHelp: '請在每台 Wings 主機部署隨附的 Go 代理，使用 host network、唯讀 Wings 設定與 Docker socket，並授予 NET_ADMIN。Panel 失聯超過五分鐘時代理會自動 fail-open。',
    reset: '重設此狀態', resetAll: '還原全部預設值', save: '儲存設定', saved: '狀態 MOTD 設定已儲存。', defaultsNote: '重設只會先更新表單，儲存後才會套用。',
    loading: '正在載入設定…', installing: '安裝中', starting: '啟動中', stopping: '停止中', offline: '離線', suspended: '已暫停', iconUploaded: '圖示已上傳。', iconRemoved: '已恢復預設圖示。',
  },
} as const;

export function strings(language: Language) { return copy[language]; }

