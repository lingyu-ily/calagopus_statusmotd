import { axiosInstance } from '@/api/axios.ts';
import { parseFromApi, serializeForApi } from '@/lib/api-transform.ts';
import { eggsResponseSchema, type EggItem, type Settings, settingsSchema } from './schemas.ts';

const base = '/api/admin/extensions/ily.gfs.statusmotd';

export async function getSettings(): Promise<Settings> {
  const { data } = await axiosInstance.get(`${base}/settings`);
  return parseFromApi(settingsSchema, data.settings);
}

export async function saveSettings(settings: Settings): Promise<Settings> {
  const { icon: _icon, ...payload } = settings;
  const { data } = await axiosInstance.put(`${base}/settings`, serializeForApi(settingsSchema.omit({ icon: true }), payload));
  return parseFromApi(settingsSchema, data.settings);
}

export async function getEggs(search = ''): Promise<EggItem[]> {
  const { data } = await axiosInstance.get(`${base}/eggs`, { params: { search, page: 1, per_page: 100 } });
  return parseFromApi(eggsResponseSchema, data).items;
}

export async function uploadIcon(file: File): Promise<Settings> {
  const { data } = await axiosInstance.post(`${base}/icon`, file, { headers: { 'Content-Type': 'image/png' } });
  return parseFromApi(settingsSchema, data.settings);
}

export async function removeIcon(): Promise<Settings> {
  const { data } = await axiosInstance.delete(`${base}/icon`);
  return parseFromApi(settingsSchema, data.settings);
}

export function iconUrl(digest: string): string { return `${base}/icon?v=${encodeURIComponent(digest)}`; }
