import { Alert, Button, Group, Image, MultiSelect, Paper, SegmentedControl, Stack, Switch, Tabs, Text, TextInput, Textarea, Title } from '@mantine/core';
import { useEffect, useMemo, useRef, useState } from 'react';
import { httpErrorToHuman } from '@/api/axios.ts';
import Spinner from '@/elements/Spinner.tsx';
import { useToast } from '@/providers/ToastProvider.tsx';
import { getEggs, getSettings, iconUrl, removeIcon, saveSettings, uploadIcon } from './api.ts';
import { DEFAULT_STATUS, normalizeSettings, type EggItem, type Settings, type StatusKey } from './schemas.ts';
import { type Language, strings } from './translations.ts';

const states: StatusKey[] = ['installing', 'starting', 'stopping', 'offline', 'suspended'];

function cloneDefaults(icon: Settings['icon']): Settings {
  return { monitoredEggUuids: [], icon, ...structuredClone(DEFAULT_STATUS) };
}

export default function ConfigurationPage() {
  const { addToast } = useToast();
  const [language, setLanguage] = useState<Language>(() => navigator.language.toLowerCase().startsWith('zh') ? 'zh-TW' : 'en');
  const t = strings(language);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [eggs, setEggs] = useState<EggItem[]>([]);
  const [active, setActive] = useState<StatusKey>('installing');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);

  useEffect(() => {
    Promise.all([getSettings(), getEggs()])
      .then(([loadedSettings, loadedEggs]) => { setSettings(loadedSettings); setEggs(loadedEggs); })
      .catch((reason) => setError(httpErrorToHuman(reason)))
      .finally(() => setLoading(false));
  }, []);

  const eggOptions = useMemo(() => eggs.map((egg) => ({ value: egg.uuid, label: egg.label })), [eggs]);
  if (loading) return <Spinner.Centered />;
  if (!settings) return <Alert color='red'>{error ?? t.loading}</Alert>;
  const status = settings[active];

  const updateStatus = (change: Partial<typeof status>) => setSettings({ ...settings, [active]: { ...status, ...change } });
  const performSave = async () => {
    setSaving(true); setError(null);
    try {
      const saved = await saveSettings(normalizeSettings(settings));
      setSettings(saved); addToast(t.saved, 'success');
    } catch (reason) {
      const message = reason instanceof Error && reason.name === 'ZodError' ? reason.message : httpErrorToHuman(reason);
      setError(message); addToast(message, 'error');
    } finally { setSaving(false); }
  };
  const chooseIcon = async (file?: File) => {
    if (!file) return;
    if (file.size > 1024 * 1024 || file.type !== 'image/png') {
      setError(language === 'zh-TW' ? '請選擇不超過 1 MB 的 PNG。' : 'Choose a PNG no larger than 1 MB.'); return;
    }
    try { const saved = await uploadIcon(file); setSettings(saved); addToast(t.iconUploaded, 'success'); }
    catch (reason) { const message = httpErrorToHuman(reason); setError(message); addToast(message, 'error'); }
    finally { if (fileInput.current) fileInput.current.value = ''; }
  };

  return (
    <Stack gap='lg'>
      <Group justify='space-between' align='start'>
        <div><Title order={3}>{t.title}</Title><Text c='dimmed'>{t.subtitle}</Text></div>
        <SegmentedControl value={language} onChange={(value) => setLanguage(value as Language)} data={[{ value: 'en', label: 'English' }, { value: 'zh-TW', label: '繁體中文' }]} />
      </Group>
      {error && <Alert color='red' withCloseButton onClose={() => setError(null)}>{error}</Alert>}

      <Paper withBorder p='md'>
        <MultiSelect searchable clearable label={t.eggs} description={t.eggsHelp} placeholder={t.eggs}
          data={eggOptions} value={settings.monitoredEggUuids}
          onChange={(monitoredEggUuids) => setSettings({ ...settings, monitoredEggUuids })} />
      </Paper>

      <Paper withBorder p='md'>
        <Stack gap='md'>
          <div><Title order={4}>{t.status}</Title></div>
          <Tabs value={active} onChange={(value) => value && setActive(value as StatusKey)}>
            <Tabs.List>{states.map((key) => <Tabs.Tab key={key} value={key}>{t[key]}</Tabs.Tab>)}</Tabs.List>
          </Tabs>
          <Switch label={t.enabled} checked={status.enabled} onChange={(event) => updateStatus({ enabled: event.currentTarget.checked })} />
          <Textarea autosize minRows={2} maxLength={512} label={t.motd} description={`${status.motd.length}/512 · § / &`} value={status.motd} onChange={(event) => updateStatus({ motd: event.currentTarget.value })} />
          <TextInput maxLength={64} label={t.version} description={`${status.displayedVersion.length}/64`} value={status.displayedVersion} onChange={(event) => updateStatus({ displayedVersion: event.currentTarget.value })} />
          <Textarea autosize minRows={2} maxLength={512} label={t.reject} description={`${status.connectionMessage.length}/512 · § / &`} value={status.connectionMessage} onChange={(event) => updateStatus({ connectionMessage: event.currentTarget.value })} />
          <Group justify='end'><Button variant='default' onClick={() => updateStatus(structuredClone(DEFAULT_STATUS[active]))}>{t.reset}</Button></Group>
        </Stack>
      </Paper>

      <Paper withBorder p='md'>
        <Group align='center'>
          <Image src={iconUrl(settings.icon.sha256)} alt={t.icon} w={64} h={64} fit='contain' />
          <Stack gap='xs' style={{ flex: 1 }}><Text fw={600}>{t.icon}</Text><Text size='sm' c='dimmed'>{t.iconHelp}</Text>
            <Group><input ref={fileInput} type='file' accept='image/png' hidden onChange={(event) => void chooseIcon(event.currentTarget.files?.[0])} />
              <Button variant='light' onClick={() => fileInput.current?.click()}>{t.upload}</Button>
              <Button variant='default' disabled={!settings.icon.custom} onClick={() => void removeIcon().then((saved) => { setSettings(saved); addToast(t.iconRemoved, 'success'); }).catch((reason) => setError(httpErrorToHuman(reason)))}>{t.remove}</Button>
            </Group>
          </Stack>
        </Group>
      </Paper>

      <Alert color='blue' title={t.deploy}>{t.deployHelp}</Alert>
      <Group justify='space-between'>
        <Button variant='default' onClick={() => setSettings(cloneDefaults(settings.icon))}>{t.resetAll}</Button>
        <Button loading={saving} onClick={() => void performSave()}>{t.save}</Button>
      </Group>
      <Text size='sm' c='dimmed'>{t.defaultsNote}</Text>
    </Stack>
  );
}
