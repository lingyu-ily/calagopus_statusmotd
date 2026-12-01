use serde::{Deserialize, Serialize};
use shared::extensions::settings::{
    ExtensionSettings, SettingsDeserializeExt, SettingsDeserializer, SettingsSerializeExt,
    SettingsSerializer,
};
use utoipa::ToSchema;

pub const MOTD_MAX: usize = 512;
pub const VERSION_MAX: usize = 64;
pub const MESSAGE_MAX: usize = 512;

#[derive(ToSchema, Serialize, Deserialize, Clone, Debug, PartialEq, Eq)]
#[serde(default)]
pub struct StatusSettings {
    pub enabled: bool,
    pub motd: String,
    pub displayed_version: String,
    pub connection_message: String,
}

impl StatusSettings {
    fn new(motd: &str, version: &str, message: &str) -> Self {
        Self {
            enabled: true,
            motd: motd.into(),
            displayed_version: version.into(),
            connection_message: message.into(),
        }
    }

    fn normalize_and_validate(&mut self, name: &str) -> Result<(), String> {
        self.motd = self.motd.trim().to_string();
        self.displayed_version = self.displayed_version.trim().to_string();
        self.connection_message = self.connection_message.trim().to_string();
        for (field, value, max) in [
            ("motd", &self.motd, MOTD_MAX),
            ("displayed_version", &self.displayed_version, VERSION_MAX),
            ("connection_message", &self.connection_message, MESSAGE_MAX),
        ] {
            if value.is_empty() {
                return Err(format!("{name}.{field} cannot be empty"));
            }
            if value.chars().count() > max {
                return Err(format!("{name}.{field} cannot exceed {max} characters"));
            }
            if value.chars().any(|character| character == '\0') {
                return Err(format!("{name}.{field} contains an invalid character"));
            }
        }
        Ok(())
    }
}

impl Default for StatusSettings {
    fn default() -> Self {
        Self::new(
            "&eServer is temporarily unavailable",
            "Please wait",
            "&ePlease try again shortly.",
        )
    }
}

#[derive(ToSchema, Serialize, Deserialize, Clone, Debug, PartialEq, Eq)]
#[serde(default)]
pub struct ExtensionSettingsData {
    pub monitored_egg_uuids: Vec<uuid::Uuid>,
    pub installing: StatusSettings,
    pub starting: StatusSettings,
    pub stopping: StatusSettings,
    pub offline: StatusSettings,
    pub suspended: StatusSettings,
    #[schema(ignore)]
    pub icon_base64: Option<String>,
    #[schema(ignore)]
    pub icon_sha256: Option<String>,
}

impl Default for ExtensionSettingsData {
    fn default() -> Self {
        Self {
            monitored_egg_uuids: Vec::new(),
            installing: StatusSettings::new(
                "&6Server installation is in progress...",
                "Installing",
                "&6This server is still installing. Please try again soon.",
            ),
            starting: StatusSettings::new(
                "&eServer is starting...",
                "Starting",
                "&eThis server is starting. Please reconnect shortly.",
            ),
            stopping: StatusSettings::new(
                "&eServer is stopping...",
                "Stopping",
                "&eThis server is stopping. Please reconnect shortly.",
            ),
            offline: StatusSettings::new(
                "&cServer is offline",
                "Offline",
                "&cThis server is currently offline.",
            ),
            suspended: StatusSettings::new(
                "&4Server is suspended",
                "Suspended",
                "&4This server has been suspended.",
            ),
            icon_base64: None,
            icon_sha256: None,
        }
    }
}

impl ExtensionSettingsData {
    pub fn normalize_and_validate(mut self) -> Result<Self, String> {
        self.monitored_egg_uuids.sort_unstable();
        self.monitored_egg_uuids.dedup();
        if self.monitored_egg_uuids.len() > 500 {
            return Err("monitored_egg_uuids cannot contain more than 500 Eggs".into());
        }
        self.installing.normalize_and_validate("installing")?;
        self.starting.normalize_and_validate("starting")?;
        self.stopping.normalize_and_validate("stopping")?;
        self.offline.normalize_and_validate("offline")?;
        self.suspended.normalize_and_validate("suspended")?;
        Ok(self)
    }

    fn from_stored(raw: Option<&str>) -> Self {
        raw.and_then(|value| serde_json::from_str(value).ok())
            .and_then(|value: Self| value.normalize_and_validate().ok())
            .unwrap_or_default()
    }
}

#[async_trait::async_trait]
impl SettingsSerializeExt for ExtensionSettingsData {
    async fn serialize(
        &self,
        serializer: SettingsSerializer,
    ) -> Result<SettingsSerializer, anyhow::Error> {
        Ok(serializer.write_serde_setting("settings", self)?)
    }
}

pub struct ExtensionSettingsDeserializer;

#[async_trait::async_trait]
impl SettingsDeserializeExt for ExtensionSettingsDeserializer {
    async fn deserialize_boxed(
        &self,
        deserializer: SettingsDeserializer<'_>,
    ) -> Result<ExtensionSettings, anyhow::Error> {
        Ok(Box::new(ExtensionSettingsData::from_stored(
            deserializer
                .read_raw_setting("settings")
                .map(|value| value.as_str()),
        )))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn defaults_define_all_five_enabled_states() {
        let settings = ExtensionSettingsData::default();
        assert!(settings.installing.enabled && settings.starting.enabled);
        assert!(
            settings.stopping.enabled && settings.offline.enabled && settings.suspended.enabled
        );
        assert!(settings.normalize_and_validate().is_ok());
    }

    #[test]
    fn values_are_trimmed_and_egg_ids_are_deduplicated() {
        let id = uuid::Uuid::new_v4();
        let mut settings = ExtensionSettingsData::default();
        settings.monitored_egg_uuids = vec![id, id];
        settings.offline.motd = "  &cOffline  ".into();
        let settings = settings.normalize_and_validate().unwrap();
        assert_eq!(settings.monitored_egg_uuids, vec![id]);
        assert_eq!(settings.offline.motd, "&cOffline");
    }

    #[test]
    fn length_limits_are_enforced() {
        let mut settings = ExtensionSettingsData::default();
        settings.offline.motd = "x".repeat(MOTD_MAX + 1);
        assert!(settings.normalize_and_validate().is_err());
    }
}
