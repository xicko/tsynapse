pub mod files;

use std::{net::IpAddr, sync::Arc};

use serde::Deserialize;
use tauri::{
    AppHandle, Manager, State, WebviewWindow,
    ipc::{Channel, InvokeBody, Request},
};
use tauri_plugin_autostart::{Error as AutostartError, ManagerExt};

use crate::{
    address::hub_address,
    click,
    clipboard::Item,
    desktop::{Desktop, View},
    errand::{Errand, Errands},
    error::{Error, Result},
    login::Choice,
    menu, mirror,
    node::{Copying, FoundHub},
    panel::{self, Part},
    permission::{self, Questions},
    screen::{self, System},
    session_window,
    settings::{Color, Settings, Theme},
    tray,
    update::Updates,
    window,
    words::{self, Language, words},
};

type App<'a> = State<'a, Arc<Desktop>>;

#[tauri::command]
pub fn watch(desktop: App<'_>, window: WebviewWindow, watcher: Channel<View>) {
    desktop.watch(window.label(), watcher);
}

#[tauri::command]
pub fn listen(errands: State<'_, Errands>, window: WebviewWindow, page: Channel<Errand>) {
    errands.listen(window.label(), page);
}

#[tauri::command]
pub async fn find_hubs(desktop: App<'_>) -> Result<Vec<FoundHub>> {
    desktop.find_hubs().await
}

#[tauri::command]
pub fn set_hub(desktop: App<'_>, address: Option<String>, others: Vec<String>) -> Result<()> {
    let hub = address.as_deref().map(hub_address).transpose()?;
    let others = others.iter().map(|other| hub_address(other));
    let others = others.collect::<std::result::Result<_, _>>()?;
    desktop.use_hub(hub, others)
}

#[tauri::command]
pub fn set_theme(desktop: App<'_>, window: WebviewWindow, theme: Theme) -> Result<()> {
    window::set_theme(&window, theme)?;
    let before = desktop.settings();
    desktop.change(|settings| {
        settings.theme = theme;
        Ok(())
    })?;
    if before.theme != theme {
        panel::set_theme(window.app_handle(), theme)?;
    }
    Ok(())
}

#[tauri::command]
pub fn set_color(desktop: App<'_>, color: Color) -> Result<()> {
    desktop.change(|settings| {
        settings.color = color;
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub fn set_size(app: AppHandle, desktop: App<'_>, percent: u16) -> Result<()> {
    desktop.change(|settings| {
        settings.size_percent = percent;
        Ok(())
    })?;
    window::set_size(&app, &desktop.settings());
    Ok(())
}

#[tauri::command]
pub fn set_language(app: AppHandle, desktop: App<'_>, language: Language) -> Result<()> {
    let before = words::spoken();
    words::speak(language);
    let changed = desktop.change(|settings| {
        settings.language = language;
        Ok(())
    });
    let told = changed.and_then(|_| {
        if before == language {
            return Ok(());
        }
        menu::rename(&app)?;
        tray::rename(&app)
    });
    if told.is_err() {
        words::speak(before);
    }
    told
}

#[tauri::command]
pub fn set_node(desktop: App<'_>, on: bool) -> Result<()> {
    desktop.change(|settings| {
        settings.node = on;
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub async fn set_wake(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let question = &words().wake;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        settings.allowed.wake = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_adb(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let question = &words().adb;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        settings.allowed.adb = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_power(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let question = &words().power;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        settings.allowed.power = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_terminal(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let question = &words().terminal;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        settings.allowed.terminal = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_agent(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    if on && desktop.settings().agent_folders.is_empty() {
        return Err(Error::NoAgentFolder);
    }
    let question = &words().agents;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        if on && settings.agent_folders.is_empty() {
            return Err(Error::NoAgentFolder);
        }
        settings.allowed.agent = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_folders(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let question = &words().folders;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        settings.allowed.folders = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_explorer(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let question = &words().explorer;
    permission::switch(&window, &desktop, &questions, question, on, |settings| {
        settings.allowed.explorer = on;
        Ok(())
    })
    .await
}

#[tauri::command]
pub async fn set_mirror(
    app: AppHandle,
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let switch = |settings: &mut Settings| {
        settings.allowed.mirror = on;
        Ok(())
    };
    if on {
        let question = &words().mirror;
        let hub = desktop.hub_for_notifications()?;
        let agreed = permission::agree(&window, hub, &questions, question).await?;
        if let Some(agreement) = agreed {
            mirror::prove(&app).await?;
            agreement.turn_on(&desktop, switch)?;
        }
        return Ok(());
    }
    desktop.change(switch)?;
    Ok(())
}

#[tauri::command]
pub async fn set_camera(
    app: AppHandle,
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let switch = |settings: &mut Settings| {
        settings.allowed.camera = on;
        Ok(())
    };
    if on {
        let question = &words().camera;
        let hub = desktop.hub_for_notifications()?;
        let agreed = permission::agree(&window, hub, &questions, question).await?;
        if let Some(agreement) = agreed {
            agreement.turn_on(&desktop, switch)?;
            #[cfg(not(target_os = "linux"))]
            crate::camera::ask_the_system(&app).await;
        }
        return Ok(());
    }
    desktop.change(switch)?;
    Ok(())
}

#[tauri::command]
pub fn set_stay_awake(desktop: App<'_>, on: bool) -> Result<()> {
    desktop.change(|settings| {
        settings.stay_awake = on;
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub async fn add_agent_folder(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
) -> Result<()> {
    let title = words().folder_for_agents;
    if let Some(folder) = permission::choose_folder(&window, &questions, title).await? {
        let folder = permission::agent_folder(folder)?;
        desktop.change(|settings| {
            settings.add_agent_folder(folder);
            Ok(())
        })?;
    }
    Ok(())
}

#[tauri::command]
pub fn remove_agent_folder(desktop: App<'_>, folder: &str) -> Result<()> {
    desktop.change(|settings| {
        settings.remove_agent_folder(folder);
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub async fn set_receive(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let receive_into = |settings: &mut Settings, folder| {
        settings.allowed.receive_folder = folder;
        Ok(())
    };
    if on {
        let title = words().folder_for_files;
        let chosen = permission::agree_on_folder(&window, &desktop, &questions, title).await?;
        if let Some((agreement, folder)) = chosen {
            agreement.turn_on(&desktop, |settings| receive_into(settings, Some(folder)))?;
        }
        return Ok(());
    }
    desktop.change(|settings| receive_into(settings, None))?;
    Ok(())
}

#[tauri::command]
pub async fn open_receive_folder(app: AppHandle) -> Result<()> {
    click::open_receive_folder(&app)
}

#[tauri::command]
pub fn open_screen(app: AppHandle, system: System, address: IpAddr) -> Result<()> {
    screen::open(&app, system, address)
}

#[tauri::command]
pub async fn open_session(app: AppHandle, session: String) -> Result<()> {
    session_window::open(&app, &session)
}

#[tauri::command]
pub fn set_start_at_login(
    app: AppHandle,
    desktop: App<'_>,
    choice: State<'_, Arc<Choice>>,
    on: bool,
) -> Result<()> {
    choice.note().map_err(AutostartError::Io)?;
    let start = app.autolaunch();
    if on {
        start.enable()?;
    } else {
        start.disable()?;
    }
    desktop.set_start_at_login(start.is_enabled()?);
    Ok(())
}

#[tauri::command]
pub fn set_tray(app: AppHandle, desktop: App<'_>, on: bool) -> Result<()> {
    tray::set_visible(&app, on)?;
    desktop.change(|settings| {
        settings.tray = on;
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub fn set_notifications(desktop: App<'_>, on: bool) -> Result<()> {
    desktop.change(|settings| {
        settings.notifications = on;
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub fn set_clipboard(desktop: App<'_>, on: bool) -> Result<()> {
    desktop.change(|settings| {
        settings.clipboard = on;
        Ok(())
    })?;
    Ok(())
}

#[tauri::command]
pub fn send_kept(desktop: App<'_>, id: &str) {
    desktop.say_copying(&Copying::Share(id));
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Taken {
    text: String,
    seconds_left: Option<u64>,
}

#[tauri::command]
pub fn take_text(app: AppHandle, desktop: App<'_>, taken: Taken) -> Result<()> {
    let Taken { text, seconds_left } = taken;
    let pastes = seconds_left.is_none() && panel::is_about_to_paste(&app);
    let text = if pastes {
        panel::without_last_breaks(&text)
    } else {
        text
    };
    let put = desktop.take(&Item::Text(text), seconds_left)?;
    leave_the_panel(&app, put, pastes);
    Ok(())
}

#[tauri::command(async)]
pub fn take_picture(app: AppHandle, desktop: App<'_>, picture: Request<'_>) -> Result<()> {
    let picture = match picture.body() {
        InvokeBody::Raw(bytes) => bytes.clone(),
        InvokeBody::Json(bytes) => {
            Vec::deserialize(bytes).map_err(|error| Error::Clipboard(error.to_string()))?
        }
    };
    let pastes = panel::is_about_to_paste(&app);
    let put = desktop.take(&Item::Picture(picture), None)?;
    leave_the_panel(&app, put, pastes);
    Ok(())
}

fn leave_the_panel(app: &AppHandle, put: u64, pastes: bool) {
    if pastes {
        panel::hide_and_paste(app, put);
    } else {
        panel::hide(app);
    }
}

#[tauri::command]
pub fn ignore_next_copy(desktop: App<'_>, on: bool) {
    desktop.ignore_next_copy(on);
}

#[tauri::command]
pub fn hide_panel(app: AppHandle) {
    panel::hide(&app);
}

#[tauri::command]
pub fn open_from_panel(app: AppHandle, errands: State<'_, Errands>, errand: Errand) {
    panel::hide(&app);
    window::show(&app);
    match errand {
        Errand::Entry(id) if errands.knows(&id) => errands.send(&id),
        Errand::Entry(_) => log::warn!("the panel asked for something unknown"),
        Errand::Message(about) => errands.open(about),
    }
}

#[tauri::command]
pub fn set_panel_shortcut(desktop: App<'_>, part: Part, keys: Option<String>) -> Result<()> {
    desktop.change(|settings| panel::shortcut::choose(&mut settings.panel, part, keys))?;
    Ok(())
}

#[tauri::command]
pub async fn set_paste(
    desktop: App<'_>,
    questions: State<'_, Questions>,
    window: WebviewWindow,
    on: bool,
) -> Result<()> {
    let switch = |settings: &mut Settings| {
        settings.allowed.paste = on;
        Ok(())
    };
    if on {
        let hub = desktop.hub_of_the_panel()?;
        let question = &words().paste;
        if let Some(agreement) = permission::agree(&window, hub, &questions, question).await? {
            agreement.turn_on(&desktop, switch)?;
        }
        return Ok(());
    }
    desktop.change(switch)?;
    Ok(())
}

#[tauri::command]
pub fn set_update_by_itself(desktop: App<'_>, updates: State<'_, Updates>, on: bool) -> Result<()> {
    desktop.change(|settings| {
        settings.update_by_itself = on;
        Ok(())
    })?;
    updates.look();
    Ok(())
}

#[tauri::command]
pub fn check_for_update(updates: State<'_, Updates>) {
    updates.look();
}

#[tauri::command]
pub fn install_update(updates: State<'_, Updates>) {
    updates.install();
}

#[tauri::command]
pub fn put_off_update(updates: State<'_, Updates>) {
    updates.later();
}
