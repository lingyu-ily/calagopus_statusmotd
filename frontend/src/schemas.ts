import { z } from 'zod';

export const statusSchema = z.object({
  enabled: z.boolean(),
  motd: z.string().trim().min(1).max(512),
  displayedVersion: z.string().trim().min(1).max(64),
  connectionMessage: z.string().trim().min(1).max(512),
});

export const iconSummarySchema = z.object({ custom: z.boolean(), sha256: z.string(), width: z.literal(64), height: z.literal(64) });

export const settingsSchema = z.object({
  monitoredEggUuids: z.array(z.uuid()).max(500),
  installing: statusSchema,
  starting: statusSchema,
  stopping: statusSchema,
  offline: statusSchema,
  suspended: statusSchema,
  icon: iconSummarySchema,
});

export const eggItemSchema = z.object({ uuid: z.uuid(), label: z.string() });
export const eggsResponseSchema = z.object({ items: z.array(eggItemSchema), total: z.number(), page: z.number(), perPage: z.number() });

export type Settings = z.infer<typeof settingsSchema>;
export type StatusSettings = z.infer<typeof statusSchema>;
export type EggItem = z.infer<typeof eggItemSchema>;
export type StatusKey = 'installing' | 'starting' | 'stopping' | 'offline' | 'suspended';

export const DEFAULT_STATUS: Record<StatusKey, StatusSettings> = {
  installing: { enabled: true, motd: '&6Server installation is in progress...', displayedVersion: 'Installing', connectionMessage: '&6This server is still installing. Please try again soon.' },
  starting: { enabled: true, motd: '&eServer is starting...', displayedVersion: 'Starting', connectionMessage: '&eThis server is starting. Please reconnect shortly.' },
  stopping: { enabled: true, motd: '&eServer is stopping...', displayedVersion: 'Stopping', connectionMessage: '&eThis server is stopping. Please reconnect shortly.' },
  offline: { enabled: true, motd: '&cServer is offline', displayedVersion: 'Offline', connectionMessage: '&cThis server is currently offline.' },
  suspended: { enabled: true, motd: '&4Server is suspended', displayedVersion: 'Suspended', connectionMessage: '&4This server has been suspended.' },
};

export function normalizeSettings(value: Settings): Settings {
  return settingsSchema.parse({
    ...value,
    monitoredEggUuids: [...new Set(value.monitoredEggUuids)].sort(),
    ...Object.fromEntries((Object.keys(DEFAULT_STATUS) as StatusKey[]).map((key) => [key, {
      ...value[key], motd: value[key].motd.trim(), displayedVersion: value[key].displayedVersion.trim(), connectionMessage: value[key].connectionMessage.trim(),
    }])),
  });
}

