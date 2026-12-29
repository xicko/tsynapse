use std::io::ErrorKind;

use tauri::{
    AppHandle, Manager, State, WebviewWindow,
    async_runtime::spawn_blocking,
    ipc::{Channel, InvokeBody, Request, Response},
};

use super::App;
use crate::{
    desktop::Desktop,
    error::{Error, Result},
    node::{Launch, Order, Progress, Wish},
    notify::show,
    to_send::{self, Chosen, Kind, Limits, ToSend},
    window,
    words::words,
};

const COPY: &str = "copy";
const FETCHED: &str = "fetched";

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
pub async fn begin_copy(app: AppHandle, window: WebviewWindow, size: u64) -> Result<Option<u32>> {
    let begin = move || app.state::<ToSend>().begin_copy(window.label(), size);
    spawn_blocking(begin).await?
}

#[tauri::command]
pub async fn add_to_copy(
    app: AppHandle,
    window: WebviewWindow,
    request: Request<'_>,
) -> Result<()> {
    let id = request.headers().get(COPY).and_then(|id| id.to_str().ok());
    let id = id.and_then(|id| id.parse().ok());
    let (Some(id), InvokeBody::Raw(piece)) = (id, request.body().clone()) else {
        return Err(Error::NotCopied(ErrorKind::InvalidInput.into()));
    };
    let add = move || {
        app.state::<ToSend>()
            .add_to_copy(window.label(), id, &piece)
    };
    spawn_blocking(add).await?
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
    let page = window.label().to_owned();
    let launch = launch(&app, &desktop)?;
    let place = move || app.state::<ToSend>().place_of(window.label(), file);
    let path = spawn_blocking(place).await??;
    let deliveries = &desktop.deliveries;
    deliveries
        .deliver(launch, &page, &wish, &path, telling(told))
        .await
}

fn telling(told: Channel<Progress>) -> impl Fn(Progress) + Send + 'static {
    move |progress| {
        if let Err(error) = told.send(progress) {
            log::warn!("the page did not hear how far a file is: {error}");
        }
    }
}

fn launch(app: &AppHandle, desktop: &Desktop) -> Result<Launch> {
    let downloads = app.path().download_dir().ok();
    let downloads = downloads.and_then(|folder| folder.into_os_string().into_string().ok());
    Launch::deliveries(&desktop.settings(), downloads).ok_or(Error::NotLinked)
}

#[tauri::command]
pub async fn fetch_file(
    app: AppHandle,
    window: WebviewWindow,
    desktop: App<'_>,
    order: Order,
    told: Channel<Progress>,
) -> Result<String> {
    let launch = launch(&app, &desktop)?;
    let deliveries = &desktop.deliveries;
    let end = deliveries
        .fetch(launch, window.label(), &order, telling(told))
        .await?;
    if end == FETCHED
        && let Some(name) = order.alone()
        && let Err(error) = tell_download(app, name.to_owned())
    {
        log::error!("the end of a download could not be shown: {error}");
    }
    Ok(end)
}

#[tauri::command]
pub async fn forget_download(
    app: AppHandle,
    window: WebviewWindow,
    desktop: App<'_>,
    id: String,
    request: String,
) -> Result<()> {
    let launch = launch(&app, &desktop)?;
    let deliveries = &desktop.deliveries;
    deliveries
        .forget(launch, window.label(), &id, &request)
        .await?;
    Ok(())
}

#[tauri::command]
pub fn tell_download(app: AppHandle, name: String) -> Result<()> {
    if window::in_front(&app).is_some() {
        return Ok(());
    }
    let words = &words().download;
    show(&app, words.finished, &(words.is_there)(&name))
}

#[tauri::command]
pub fn stop_delivery(desktop: App<'_>, id: String) {
    desktop.deliveries.stop(id);
}

#[tauri::command]
pub async fn read_file_to_send(
    app: AppHandle,
    window: WebviewWindow,
    id: u32,
    start: u64,
    end: u64,
) -> Result<Response> {
    let read = move || app.state::<ToSend>().read(window.label(), id, start, end);
    spawn_blocking(read).await?.map(Response::new)
}

#[tauri::command]
pub fn forget_files_to_send(window: WebviewWindow, files: State<'_, ToSend>, ids: Vec<u32>) {
    files.forget(window.label(), &ids);
}
