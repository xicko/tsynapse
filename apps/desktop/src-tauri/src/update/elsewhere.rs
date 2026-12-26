use std::{env, path::Path};

use tauri::{AppHandle, async_runtime::spawn_blocking};
use tauri_plugin_updater::Update;

use super::{follower::Failure, installers};
use crate::error::Result;

pub fn arrive(app: &AppHandle, _: &Path) -> Option<Failure> {
    let name = app.package_info().name.clone();
    spawn_blocking(move || {
        if let Err(error) = installers::forget(&env::temp_dir(), &name) {
            log::debug!("the installers of earlier updates were not looked for: {error}");
        }
    });
    None
}

pub fn reached_the_hub(_: &AppHandle) {}

pub fn leave(_: &AppHandle) {}

pub fn works_by_itself() -> bool {
    false
}

pub async fn replace(app: &AppHandle, update: &Update, _: String, content: Vec<u8>) -> Result<()> {
    let update = update.clone();
    spawn_blocking(move || update.install(content)).await??;
    app.request_restart();
    Ok(())
}
