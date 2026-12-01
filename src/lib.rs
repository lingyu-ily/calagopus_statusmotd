use shared::{
    State,
    extensions::{Extension, ExtensionRouteBuilder, settings as extension_settings},
};
use std::sync::Arc;

mod routes;
mod settings;

pub const PACKAGE_NAME: &str = "ily.gfs.statusmotd";

#[derive(Default)]
pub struct ExtensionStruct;

#[async_trait::async_trait]
impl Extension for ExtensionStruct {
    async fn initialize(&mut self, _state: State) {
        tracing::info!(
            extension = PACKAGE_NAME,
            "Status MOTD extension initialized"
        );
    }

    async fn initialize_router(
        &mut self,
        state: State,
        builder: ExtensionRouteBuilder,
    ) -> ExtensionRouteBuilder {
        builder
            .add_admin_api_router(|router| {
                router.nest(
                    "/extensions/ily.gfs.statusmotd",
                    routes::admin::router(&state),
                )
            })
            .add_remote_api_router(|router| {
                router.nest(
                    "/extensions/ily.gfs.statusmotd",
                    routes::remote::router(&state),
                )
            })
    }

    async fn settings_deserializer(
        &self,
        _state: State,
    ) -> extension_settings::ExtensionSettingsDeserializer {
        Arc::new(settings::ExtensionSettingsDeserializer)
    }
}
