use tauri::{
    AppHandle, Manager, State, WebviewWindow,
    async_runtime::spawn_blocking,
    ipc::{Channel, Response},
};

use super::App;
use crate::{
    error::{Error, Result},
    node::{Launch, Progress, Wish},
    to_send::{self, Chosen, Kind, Limits, ToSend},
};

#[tauri::command]
pub async fn take_files_to_send(
    app: AppHandle,
    window: WebviewWindow,
    most: usize,
    most_counted: usize,
) -> Result<Option<Chosen>> {
    let limits = Limits { most, most_counted };
    let chosen = spawn_blocking(move || app.state::<ToSend>().take(window.label(), limits)).await?;
    Ok(chosen)
}

#[tauri::command]
pub async fn choose_files_to_send(
    app: AppHandle,
    window: WebviewWindow,
    kind: Kind,
    most: usize,
    most_counted: usize,
) -> Result<Option<Chosen>> {
    let limits = Limits { most, most_counted };
    let paths = to_send::ask(&window, kind).await?;
    if paths.is_empty() {
        return Ok(None);
    }
    let show = move || app.state::<ToSend>().show(window.label(), paths, limits);
    Ok(Some(spawn_blocking(show).await?))
}

#[tauri::command]
pub async fn deliver_file(
    app: AppHandle,
    window: WebviewWindow,
    desktop: App<'_>,
    file: u32,
    wish: Wish,
    told: Channel<Progress>,
) -> Result<String> {
    let path = spawn_blocking(move || app.state::<ToSend>().place_of(file)).await??;
    let tell = move |progress| {
        if let Err(error) = told.send(progress) {
            log::warn!("the page did not hear how far a file is: {error}");
        }
    };
    let launch = Launch::deliveries(&desktop.settings()).ok_or(Error::NotLinked)?;
    let deliveries = &desktop.deliveries;
    let page = window.label();
    deliveries.deliver(launch, page, &wish, &path, tell).await
}

#[tauri::command]
pub fn stop_delivery(desktop: App<'_>, id: String) {
    desktop.deliveries.stop(id);
}

#[tauri::command]
pub async fn read_file_to_send(app: AppHandle, id: u32, start: u64, end: u64) -> Result<Response> {
    let read = spawn_blocking(move || app.state::<ToSend>().read(id, start, end)).await?;
    read.map(Response::new)
}

#[tauri::command]
pub fn forget_files_to_send(files: State<'_, ToSend>, ids: Vec<u32>) {
    files.forget(&ids);
}
