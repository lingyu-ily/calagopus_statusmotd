use crate::{
    PACKAGE_NAME,
    settings::{ExtensionSettingsData, StatusSettings},
};
use axum::http::{HeaderMap, StatusCode};
use base64::Engine;
use flate2::{Compression, write::GzEncoder};
use serde::Serialize;
use sha2::{Digest, Sha256};
use shared::{
    GetState, State,
    models::node::GetNode,
    response::{ApiResponse, ApiResponseResult},
};
use sqlx::Row;
use std::{collections::BTreeMap, io::Write};
use utoipa::ToSchema;
use utoipa_axum::{router::OpenApiRouter, routes};

const DEFAULT_ICON: &[u8] = include_bytes!("../../assets/default-icon.png");

fn response_etag(body: &[u8]) -> String {
    format!("\"{}\"", hex::encode(Sha256::digest(body)))
}

#[derive(ToSchema, Serialize, Clone, Copy, Debug, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum PanelState {
    Suspended,
    Installing,
    Offline,
    Runtime,
}

pub fn classify_panel_state(suspended: bool, status: Option<&str>) -> PanelState {
    if suspended {
        return PanelState::Suspended;
    }
    match status {
        Some("INSTALLING") => PanelState::Installing,
        Some("INSTALL_FAILED" | "RESTORING_BACKUP" | "BACKUP_RESTORE_FAILED") => {
            PanelState::Offline
        }
        _ => PanelState::Runtime,
    }
}

#[derive(ToSchema, Serialize, Clone)]
struct SnapshotSettings {
    installing: StatusSettings,
    starting: StatusSettings,
    stopping: StatusSettings,
    offline: StatusSettings,
    suspended: StatusSettings,
}

#[derive(ToSchema, Serialize, Clone)]
struct Allocation {
    uuid: uuid::Uuid,
    ip: String,
    port: u16,
}

#[derive(ToSchema, Serialize, Clone)]
struct SnapshotServer {
    uuid: uuid::Uuid,
    egg_uuid: uuid::Uuid,
    panel_state: PanelState,
    allocations: Vec<Allocation>,
}

#[derive(ToSchema, Serialize)]
struct Snapshot {
    version: u8,
    node_uuid: uuid::Uuid,
    settings: SnapshotSettings,
    favicon_data_uri: String,
    servers: Vec<SnapshotServer>,
}

#[utoipa::path(get, path = "/snapshot", responses((status = OK, body = inline(Snapshot)), (status = NOT_MODIFIED)))]
async fn snapshot_get(state: GetState, node: GetNode, headers: HeaderMap) -> ApiResponseResult {
    let settings = state
        .settings
        .get()
        .await?
        .get_extension_settings::<ExtensionSettingsData>(PACKAGE_NAME)?
        .clone();
    let mut servers: BTreeMap<uuid::Uuid, SnapshotServer> = BTreeMap::new();
    if !settings.monitored_egg_uuids.is_empty() {
        let rows = sqlx::query("SELECT s.uuid AS server_uuid, s.egg_uuid, s.suspended, s.status::text AS status, sa.allocation_uuid, host(na.ip) AS ip, na.port FROM servers s JOIN server_allocations sa ON sa.server_uuid = s.uuid JOIN node_allocations na ON na.uuid = sa.allocation_uuid WHERE s.node_uuid = $1 AND s.egg_uuid = ANY($2) ORDER BY s.uuid, na.port")
            .bind(node.uuid).bind(&settings.monitored_egg_uuids).fetch_all(state.database.read()).await?;
        for row in rows {
            let server_uuid: uuid::Uuid = row.try_get("server_uuid")?;
            let port: i32 = row.try_get("port")?;
            let entry = servers
                .entry(server_uuid)
                .or_insert_with(|| SnapshotServer {
                    uuid: server_uuid,
                    egg_uuid: row.try_get("egg_uuid").expect("selected egg UUID is valid"),
                    panel_state: classify_panel_state(
                        row.try_get("suspended").unwrap_or(false),
                        row.try_get::<Option<String>, _>("status")
                            .ok()
                            .flatten()
                            .as_deref(),
                    ),
                    allocations: Vec::new(),
                });
            if let Ok(port) = u16::try_from(port) {
                entry.allocations.push(Allocation {
                    uuid: row.try_get("allocation_uuid")?,
                    ip: row.try_get("ip")?,
                    port,
                });
            }
        }
    }
    let icon = settings
        .icon_base64
        .clone()
        .unwrap_or_else(|| base64::engine::general_purpose::STANDARD.encode(DEFAULT_ICON));
    let snapshot = Snapshot {
        version: 1,
        node_uuid: node.uuid,
        settings: SnapshotSettings {
            installing: settings.installing,
            starting: settings.starting,
            stopping: settings.stopping,
            offline: settings.offline,
            suspended: settings.suspended,
        },
        favicon_data_uri: format!("data:image/png;base64,{icon}"),
        servers: servers.into_values().collect(),
    };
    let body = serde_json::to_vec(&snapshot)?;
    let etag = response_etag(&body);
    if headers
        .get(axum::http::header::IF_NONE_MATCH)
        .and_then(|value| value.to_str().ok())
        == Some(etag.as_str())
    {
        return ApiResponse::new(axum::body::Body::empty())
            .with_status(StatusCode::NOT_MODIFIED)
            .with_header("etag", &etag)
            .ok();
    }
    let accepts_gzip = headers
        .get(axum::http::header::ACCEPT_ENCODING)
        .and_then(|value| value.to_str().ok())
        .is_some_and(|value| value.split(',').any(|item| item.trim().starts_with("gzip")));
    let mut response = if accepts_gzip {
        let mut encoder = GzEncoder::new(Vec::new(), Compression::fast());
        encoder.write_all(&body)?;
        ApiResponse::new(axum::body::Body::from(encoder.finish()?))
            .with_header("content-encoding", "gzip")
    } else {
        ApiResponse::new(axum::body::Body::from(body))
    };
    response = response
        .with_header("content-type", "application/json")
        .with_header("etag", &etag)
        .with_header("cache-control", "private, no-cache")
        .with_header("vary", "Accept-Encoding");
    response.ok()
}

pub fn router(state: &State) -> OpenApiRouter<State> {
    OpenApiRouter::new()
        .routes(routes!(snapshot_get))
        .with_state(state.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn panel_state_priority_is_fixed() {
        assert_eq!(
            classify_panel_state(true, Some("INSTALLING")),
            PanelState::Suspended
        );
        assert_eq!(
            classify_panel_state(false, Some("INSTALLING")),
            PanelState::Installing
        );
        assert_eq!(
            classify_panel_state(false, Some("INSTALL_FAILED")),
            PanelState::Offline
        );
        assert_eq!(
            classify_panel_state(false, Some("RESTORING_BACKUP")),
            PanelState::Offline
        );
        assert_eq!(classify_panel_state(false, None), PanelState::Runtime);
    }

    #[test]
    fn etag_is_stable_and_content_sensitive() {
        assert_eq!(response_etag(b"snapshot"), response_etag(b"snapshot"));
        assert_ne!(response_etag(b"snapshot"), response_etag(b"changed"));
    }
}
