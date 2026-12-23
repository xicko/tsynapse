use std::{sync::Arc, thread};

use serde::Serialize;
use tauri::{AppHandle, Config, async_runtime::block_on};
use tauri_plugin_updater::UpdaterExt;

use crate::{
    comeback::Comeback,
    desktop::Desktop,
    error::{Error, Result},
    tray,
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

pub async fn install(app: &AppHandle, desktop: &Arc<Desktop>, comeback: &Comeback) -> Result<()> {
    if !is_configured(app.config()) {
        return Err(Error::NoUpdates);
    }
    let leaving = (app.clone(), Arc::clone(desktop));
    let updater = app
        .updater_builder()
        .on_before_exit(move || leave(&leaving.0, &leaving.1))
        .build()?;
    if let Some(update) = updater.check().await? {
        comeback.plan()?;
        if let Err(error) = update.download_and_install(|_, _| {}, || {}).await {
            comeback.take();
            stay(app, desktop);
            return Err(error.into());
        }
        app.request_restart();
    }
    Ok(())
}

fn leave(app: &AppHandle, desktop: &Arc<Desktop>) {
    let desktop = Arc::clone(desktop);
    if thread::spawn(move || block_on(desktop.end_programs()))
        .join()
        .is_err()
    {
        log::error!("the programs could not be ended before the update");
    }
    show_tray(app, false);
}

fn stay(app: &AppHandle, desktop: &Desktop) {
    desktop.start_programs_again();
    show_tray(app, desktop.settings().tray);
}

fn show_tray(app: &AppHandle, visible: bool) {
    if let Err(error) = tray::set_visible(app, visible) {
        log::error!("the tray icon could not be changed for the update: {error}");
    }
}
