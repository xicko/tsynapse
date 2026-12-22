use std::{sync::Arc, thread};

use serde::Serialize;
use tauri::{AppHandle, Config, async_runtime::block_on};
use tauri_plugin_updater::UpdaterExt;

use crate::{
    desktop::Desktop,
    error::{Error, Result},
};

#[derive(Serialize)]
pub struct Available {
    version: String,
    notes: Option<String>,
}

pub fn is_configured(config: &Config) -> bool {
    config.plugins.0.contains_key("updater")
}

pub async fn check(app: &AppHandle) -> Result<Option<Available>> {
    if !is_configured(app.config()) {
        return Err(Error::NoUpdates);
    }
    let update = app.updater()?.check().await?;
    Ok(update.map(|update| Available {
        version: update.version,
        notes: update.body,
    }))
}

pub async fn install(app: &AppHandle, desktop: Arc<Desktop>) -> Result<()> {
    if !is_configured(app.config()) {
        return Err(Error::NoUpdates);
    }
    let updater = app
        .updater_builder()
        .on_before_exit(move || end_node(&desktop))
        .build()?;
    if let Some(update) = updater.check().await? {
        update.download_and_install(|_, _| {}, || {}).await?;
        app.request_restart();
    }
    Ok(())
}

fn end_node(desktop: &Arc<Desktop>) {
    let desktop = Arc::clone(desktop);
    if thread::spawn(move || block_on(desktop.end_node()))
        .join()
        .is_err()
    {
        log::error!("the node could not be ended before the update");
    }
}
