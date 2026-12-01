use crate::{
    PACKAGE_NAME,
    settings::{ExtensionSettingsData, StatusSettings},
};
use axum::{body::Bytes, extract::Query, http::StatusCode};
use base64::Engine;
use image::{
    ImageEncoder, ImageFormat, ImageReader, codecs::png::PngEncoder, imageops::FilterType,
};
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use shared::{
    ApiError, GetState, State,
    models::{
        ByUuid, admin_activity::GetAdminActivityLogger, nest_egg::NestEgg,
        user::GetPermissionManager,
    },
    response::{ApiResponse, ApiResponseResult},
};
use sqlx::Row;
use utoipa::ToSchema;
use utoipa_axum::{router::OpenApiRouter, routes};

const ICON_PATH: &str = "privatedata/extensions/ily.gfs.statusmotd/icon.png";
const DEFAULT_ICON: &[u8] = include_bytes!("../../assets/default-icon.png");

#[derive(ToSchema, Serialize)]
struct IconSummary {
    custom: bool,
    sha256: String,
    width: u16,
    height: u16,
}

#[derive(ToSchema, Serialize)]
struct SettingsView {
    monitored_egg_uuids: Vec<uuid::Uuid>,
    installing: StatusSettings,
    starting: StatusSettings,
    stopping: StatusSettings,
    offline: StatusSettings,
    suspended: StatusSettings,
    icon: IconSummary,
}

impl SettingsView {
    fn from_settings(settings: &ExtensionSettingsData) -> Self {
        let digest = settings
            .icon_sha256
            .clone()
            .unwrap_or_else(default_icon_digest);
        Self {
            monitored_egg_uuids: settings.monitored_egg_uuids.clone(),
            installing: settings.installing.clone(),
            starting: settings.starting.clone(),
            stopping: settings.stopping.clone(),
            offline: settings.offline.clone(),
            suspended: settings.suspended.clone(),
            icon: IconSummary {
                custom: settings.icon_base64.is_some(),
                sha256: digest,
                width: 64,
                height: 64,
            },
        }
    }
}

#[derive(ToSchema, Deserialize)]
struct SettingsInput {
    monitored_egg_uuids: Vec<uuid::Uuid>,
    installing: StatusSettings,
    starting: StatusSettings,
    stopping: StatusSettings,
    offline: StatusSettings,
    suspended: StatusSettings,
}

#[derive(ToSchema, Serialize)]
struct SettingsResponse {
    settings: SettingsView,
}

fn current_settings(
    settings: &shared::settings::AppSettings,
) -> Result<ExtensionSettingsData, anyhow::Error> {
    Ok(settings
        .get_extension_settings::<ExtensionSettingsData>(PACKAGE_NAME)?
        .clone())
}

fn default_icon_digest() -> String {
    hex::encode(Sha256::digest(DEFAULT_ICON))
}

async fn validate_eggs(state: &State, uuids: &[uuid::Uuid]) -> Result<(), ApiResponse> {
    for uuid in uuids {
        if NestEgg::by_uuid_optional(&state.database, *uuid)
            .await
            .map_err(ApiResponse::from)?
            .is_none()
        {
            return Err(ApiResponse::error(format!("Egg not found: {uuid}"))
                .with_status(StatusCode::BAD_REQUEST));
        }
    }
    Ok(())
}

#[utoipa::path(get, path = "/settings", responses((status = OK, body = inline(SettingsResponse))))]
async fn settings_get(state: GetState, permissions: GetPermissionManager) -> ApiResponseResult {
    permissions.has_admin_permission("extensions.manage")?;
    let settings = current_settings(&*state.settings.get().await?)?;
    ApiResponse::new_serialized(SettingsResponse {
        settings: SettingsView::from_settings(&settings),
    })
    .ok()
}

#[utoipa::path(put, path = "/settings", request_body = inline(SettingsInput), responses(
    (status = OK, body = inline(SettingsResponse)), (status = BAD_REQUEST, body = ApiError)
))]
async fn settings_put(
    state: GetState,
    permissions: GetPermissionManager,
    activity_logger: GetAdminActivityLogger,
    shared::Payload(input): shared::Payload<SettingsInput>,
) -> ApiResponseResult {
    permissions.has_admin_permission("extensions.manage")?;
    validate_eggs(&state, &input.monitored_egg_uuids)
        .await
        .map_err(|response| response)?;

    let mut app_settings = state.settings.get_mut().await?;
    let previous = current_settings(&app_settings)?;
    let data = ExtensionSettingsData {
        monitored_egg_uuids: input.monitored_egg_uuids,
        installing: input.installing,
        starting: input.starting,
        stopping: input.stopping,
        offline: input.offline,
        suspended: input.suspended,
        icon_base64: previous.icon_base64,
        icon_sha256: previous.icon_sha256,
    };
    let data = match data.normalize_and_validate() {
        Ok(data) => data,
        Err(error) => {
            return ApiResponse::error(error)
                .with_status(StatusCode::BAD_REQUEST)
                .ok();
        }
    };
    *app_settings.get_mut_extension_settings::<ExtensionSettingsData>(PACKAGE_NAME)? = data.clone();
    app_settings.save().await?;
    activity_logger
        .log(
            "settings:extensions.update",
            serde_json::json!({
                "extension": PACKAGE_NAME, "monitored_egg_count": data.monitored_egg_uuids.len()
            }),
        )
        .await;
    ApiResponse::new_serialized(SettingsResponse {
        settings: SettingsView::from_settings(&data),
    })
    .ok()
}

#[derive(ToSchema, Deserialize)]
struct EggsQuery {
    search: Option<String>,
    #[serde(default = "default_page")]
    page: i64,
    #[serde(default = "default_per_page")]
    per_page: i64,
}
const fn default_page() -> i64 {
    1
}
const fn default_per_page() -> i64 {
    100
}

#[derive(ToSchema, Serialize)]
struct EggItem {
    uuid: uuid::Uuid,
    label: String,
}
#[derive(ToSchema, Serialize)]
struct EggsResponse {
    items: Vec<EggItem>,
    total: i64,
    page: i64,
    per_page: i64,
}

#[utoipa::path(get, path = "/eggs", responses((status = OK, body = inline(EggsResponse))))]
async fn eggs_get(
    state: GetState,
    permissions: GetPermissionManager,
    Query(query): Query<EggsQuery>,
) -> ApiResponseResult {
    permissions.has_admin_permission("extensions.manage")?;
    let page = query.page.max(1);
    let per_page = query.per_page.clamp(1, 100);
    let search = query
        .search
        .as_deref()
        .map(str::trim)
        .filter(|value| !value.is_empty());
    let rows = sqlx::query("SELECT nest_eggs.uuid, nests.name || ' / ' || nest_eggs.name AS label, COUNT(*) OVER() AS total_count FROM nest_eggs JOIN nests ON nests.uuid = nest_eggs.nest_uuid WHERE $1::text IS NULL OR nest_eggs.name ILIKE '%' || $1 || '%' OR nests.name ILIKE '%' || $1 || '%' ORDER BY nests.name, nest_eggs.name LIMIT $2 OFFSET $3")
        .bind(search).bind(per_page).bind((page - 1) * per_page).fetch_all(state.database.read()).await?;
    let total = rows
        .first()
        .map(|row| row.try_get("total_count"))
        .transpose()?
        .unwrap_or(0);
    let items = rows
        .into_iter()
        .map(|row| {
            Ok(EggItem {
                uuid: row.try_get("uuid")?,
                label: row.try_get("label")?,
            })
        })
        .collect::<Result<Vec<_>, sqlx::Error>>()?;
    ApiResponse::new_serialized(EggsResponse {
        items,
        total,
        page,
        per_page,
    })
    .ok()
}

fn normalize_png(bytes: &[u8]) -> Result<Vec<u8>, String> {
    if bytes.len() > 1024 * 1024 {
        return Err("icon cannot exceed 1 MB".into());
    }
    if !bytes.starts_with(&[137, 80, 78, 71, 13, 10, 26, 10]) {
        return Err("icon must be a PNG image".into());
    }
    let mut reader = ImageReader::new(std::io::Cursor::new(bytes));
    reader.set_format(ImageFormat::Png);
    let mut limits = image::Limits::default();
    limits.max_alloc = Some(64 * 1024 * 1024);
    limits.max_image_width = Some(4096);
    limits.max_image_height = Some(4096);
    reader.limits(limits);
    let image = reader
        .decode()
        .map_err(|_| "unable to decode PNG image".to_string())?;
    if image.width() != image.height() {
        return Err("icon must be square".into());
    }
    if !(1..=4096).contains(&image.width()) {
        return Err("icon dimensions must be between 1 and 4096 pixels".into());
    }
    let image = image
        .resize_exact(64, 64, FilterType::Lanczos3)
        .into_rgba8();
    let mut output = Vec::new();
    PngEncoder::new(&mut output)
        .write_image(image.as_raw(), 64, 64, image::ExtendedColorType::Rgba8)
        .map_err(|_| "unable to encode normalized PNG".to_string())?;
    Ok(output)
}

async fn icon_response(state: &State, permissions: &GetPermissionManager) -> ApiResponseResult {
    permissions.has_admin_permission("extensions.manage")?;
    let settings = current_settings(&*state.settings.get().await?)?;
    let bytes = settings
        .icon_base64
        .as_deref()
        .and_then(|value| base64::engine::general_purpose::STANDARD.decode(value).ok())
        .unwrap_or_else(|| DEFAULT_ICON.to_vec());
    ApiResponse::new(axum::body::Body::from(bytes))
        .with_header("content-type", "image/png")
        .with_header("cache-control", "no-store")
        .ok()
}

#[utoipa::path(get, path = "/icon", responses((status = OK, content_type = "image/png")))]
async fn icon_get(state: GetState, permissions: GetPermissionManager) -> ApiResponseResult {
    icon_response(&state, &permissions).await
}

#[utoipa::path(post, path = "/icon", request_body(content = String, content_type = "image/png"), responses(
    (status = OK, body = inline(SettingsResponse)), (status = BAD_REQUEST, body = ApiError)
))]
async fn icon_post(
    state: GetState,
    permissions: GetPermissionManager,
    activity_logger: GetAdminActivityLogger,
    body: Bytes,
) -> ApiResponseResult {
    permissions.has_admin_permission("extensions.manage")?;
    let normalized = match normalize_png(&body) {
        Ok(bytes) => bytes,
        Err(error) => {
            return ApiResponse::error(error)
                .with_status(StatusCode::BAD_REQUEST)
                .ok();
        }
    };
    let digest = hex::encode(Sha256::digest(&normalized));
    state
        .storage
        .store(ICON_PATH, normalized.as_slice(), "image/png")
        .await?;
    let mut app_settings = state.settings.get_mut().await?;
    let mut settings = current_settings(&app_settings)?;
    settings.icon_base64 = Some(base64::engine::general_purpose::STANDARD.encode(&normalized));
    settings.icon_sha256 = Some(digest.clone());
    *app_settings.get_mut_extension_settings::<ExtensionSettingsData>(PACKAGE_NAME)? =
        settings.clone();
    app_settings.save().await?;
    activity_logger
        .log(
            "settings:extensions.icon-upload",
            serde_json::json!({ "extension": PACKAGE_NAME, "sha256": digest }),
        )
        .await;
    ApiResponse::new_serialized(SettingsResponse {
        settings: SettingsView::from_settings(&settings),
    })
    .ok()
}

#[utoipa::path(delete, path = "/icon", responses((status = OK, body = inline(SettingsResponse))))]
async fn icon_delete(
    state: GetState,
    permissions: GetPermissionManager,
    activity_logger: GetAdminActivityLogger,
) -> ApiResponseResult {
    permissions.has_admin_permission("extensions.manage")?;
    state.storage.remove(Some(ICON_PATH)).await?;
    let mut app_settings = state.settings.get_mut().await?;
    let mut settings = current_settings(&app_settings)?;
    settings.icon_base64 = None;
    settings.icon_sha256 = None;
    *app_settings.get_mut_extension_settings::<ExtensionSettingsData>(PACKAGE_NAME)? =
        settings.clone();
    app_settings.save().await?;
    activity_logger
        .log(
            "settings:extensions.icon-delete",
            serde_json::json!({ "extension": PACKAGE_NAME }),
        )
        .await;
    ApiResponse::new_serialized(SettingsResponse {
        settings: SettingsView::from_settings(&settings),
    })
    .ok()
}

pub fn router(state: &State) -> OpenApiRouter<State> {
    OpenApiRouter::new()
        .routes(routes!(settings_get))
        .routes(routes!(settings_put))
        .routes(routes!(eggs_get))
        .routes(routes!(icon_get))
        .routes(routes!(icon_post))
        .routes(routes!(icon_delete))
        .with_state(state.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn rejects_non_png_and_non_square_images() {
        assert!(normalize_png(b"not png").is_err());
        let image = image::RgbaImage::new(2, 3);
        let mut data = Vec::new();
        PngEncoder::new(&mut data)
            .write_image(image.as_raw(), 2, 3, image::ExtendedColorType::Rgba8)
            .unwrap();
        assert!(normalize_png(&data).is_err());
    }
}
