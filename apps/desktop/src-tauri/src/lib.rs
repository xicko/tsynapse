mod address;
#[cfg(not(target_os = "linux"))]
mod camera;
#[cfg(target_os = "macos")]
mod center;
mod click;
mod clipboard;
#[cfg(target_os = "macos")]
mod closing;
mod comeback;
mod commands;
#[cfg(target_os = "macos")]
mod covered;
#[cfg(target_os = "linux")]
mod dead_page;
mod desktop;
mod dialog;
mod downloads;
mod errand;
mod error;
#[cfg(target_os = "macos")]
mod finder;
#[cfg(target_os = "macos")]
mod heard;
mod leaving;
mod login;
#[cfg(target_os = "macos")]
mod mac_window;
mod menu;
mod mirror;
mod node;
mod notify;
mod page;
#[cfg(target_os = "macos")]
mod page_ends;
mod panel;
mod permission;
mod screen;
mod session_window;
mod settings;
mod shown;
mod stage;
#[cfg(test)]
mod testing;
mod text;
mod to_send;
#[cfg(windows)]
mod toast;
mod tray;
mod update;
mod window;
mod words;

use std::{
    env::{self, consts::EXE_SUFFIX},
    path::{Path, PathBuf},
    process::ExitCode,
    sync::Arc,
};

use tauri::{
    App, AppHandle, Builder, Manager, RunEvent, Wry, async_runtime::block_on, plugin::TauriPlugin,
};
use tauri_plugin_autostart::ManagerExt;
use tauri_plugin_log::{RotationStrategy, Target, TargetKind};

use crate::{
    comeback::Comeback,
    desktop::{Desktop, Setup},
    downloads::Downloads,
    errand::Errands,
    leaving::Leaving,
    login::Choice,
    page::Page,
    panel::Panel,
    permission::Questions,
    settings::SettingsFile,
    stage::MainWindow,
    to_send::ToSend,
    tray::Requests,
    update::Updates,
};

const LARGEST_LOG: u128 = 1_000_000;

pub fn start() -> ExitCode {
    if mirror::is_asked_for(env::args_os()) {
        return mirror::read_aloud();
    }
    #[cfg(not(target_os = "linux"))]
    if camera::is_asked_for(env::args_os()) {
        return camera::read();
    }
    #[cfg(target_os = "macos")]
    if let Some(folder) = update::folder_to_watch(env::args_os()) {
        return update::watch(&folder);
    }
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("tsynapse could not start: {error}");
            ExitCode::FAILURE
        }
    }
}

fn run() -> tauri::Result<()> {
    let context = tauri::generate_context!();
    let mut builder = Builder::default()
        .plugin(tauri_plugin_single_instance::init(
            |app, arguments, folder| {
                to_send::offer(app, to_send::named_in(&arguments, Path::new(&folder)));
                if !window::starts_hidden(arguments) {
                    window::show(app);
                }
            },
        ))
        .plugin(log_to_a_file())
        .plugin(
            tauri_plugin_autostart::Builder::new()
                .arg(window::HIDDEN)
                .build(),
        )
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_notification::init())
        .plugin(
            tauri_plugin_opener::Builder::new()
                .open_js_links_on_click(false)
                .build(),
        );
    if update::is_configured(context.config()) {
        builder = builder.plugin(tauri_plugin_updater::Builder::new().build());
    }
    with_parts_of_the_system(builder)
        .invoke_handler(tauri::generate_handler![
            commands::watch,
            commands::listen,
            commands::find_hubs,
            commands::set_hub,
            commands::set_theme,
            commands::set_color,
            commands::set_size,
            commands::set_language,
            commands::set_node,
            commands::set_wake,
            commands::set_adb,
            commands::set_power,
            commands::set_terminal,
            commands::set_agent,
            commands::set_folders,
            commands::set_explorer,
            commands::set_mirror,
            commands::set_camera,
            commands::add_agent_folder,
            commands::remove_agent_folder,
            commands::set_receive,
            commands::open_receive_folder,
            commands::open_screen,
            commands::open_session,
            commands::set_start_at_login,
            commands::set_stay_awake,
            commands::set_tray,
            commands::set_notifications,
            commands::set_clipboard,
            commands::send_kept,
            commands::take_text,
            commands::take_picture,
            commands::files::take_files_to_send,
            commands::files::choose_files_to_send,
            commands::files::begin_copy,
            commands::files::add_to_copy,
            commands::files::deliver_file,
            commands::files::stop_delivery,
            commands::files::fetch_file,
            commands::files::forget_download,
            commands::files::tell_download,
            commands::files::read_file_to_send,
            commands::files::forget_files_to_send,
            commands::ignore_next_copy,
            commands::hide_panel,
            commands::open_from_panel,
            commands::set_panel_shortcut,
            commands::set_paste,
            commands::set_update_by_itself,
            commands::check_for_update,
            commands::install_update,
            commands::put_off_update,
        ])
        .setup(|app| Ok(set_up(app)?))
        .build(context)?
        .run(handle);
    Ok(())
}

fn with_parts_of_the_system(mut builder: Builder<Wry>) -> Builder<Wry> {
    #[cfg(target_os = "macos")]
    {
        builder = builder
            .plugin(tauri_nspanel::init())
            .manage(page_ends::PageEnds::default())
            .manage(covered::Covers::default())
            .on_web_content_process_terminate(page_ends::load_again);
    }
    #[cfg(not(target_os = "linux"))]
    {
        builder = builder.register_uri_scheme_protocol(camera::SCHEME, camera::serve);
    }
    #[cfg(not(target_os = "macos"))]
    {
        builder = builder.plugin(keep_the_place_of_the_window());
    }
    builder
}

#[cfg(not(target_os = "macos"))]
fn keep_the_place_of_the_window() -> TauriPlugin<Wry> {
    use tauri_plugin_window_state::{Builder as Keeper, StateFlags};

    Keeper::new()
        .with_state_flags(StateFlags::SIZE | StateFlags::POSITION | StateFlags::MAXIMIZED)
        .with_filter(|label| label == window::LABEL)
        .build()
}

fn log_to_a_file() -> TauriPlugin<Wry> {
    tauri_plugin_log::Builder::new()
        .level(log::LevelFilter::Info)
        .max_file_size(LARGEST_LOG)
        .rotation_strategy(RotationStrategy::KeepOne)
        .clear_targets()
        .target(Target::new(TargetKind::Stdout))
        .target(Target::new(TargetKind::LogDir { file_name: None }))
        .build()
}

fn set_up(app: &App) -> error::Result<()> {
    let app = app.handle();
    let folder = app.path().app_config_dir()?;
    let comeback = Comeback::new(&folder);
    let choice = Arc::new(Choice::new(&folder));
    app.manage(Requests::default());
    #[cfg(not(target_os = "linux"))]
    let use_cameras = camera::about(app)?;
    #[cfg(target_os = "linux")]
    let use_cameras = |_| {};
    let desktop = Desktop::start(Setup {
        file: SettingsFile::new(&folder),
        tsyn: tsyn()?,
        start_at_login: app.autolaunch().is_enabled().unwrap_or_default(),
        updates: update::is_configured(app.config()),
        system: env::consts::OS,
        screens: screen::openable(),
        version: app.package_info().version.to_string(),
        release: option_env!("TSYN_RELEASE").filter(|release| !release.is_empty()),
        package: update::package(),
        show_message: Box::new(notify::about(app.clone())),
        withdraw_messages: Box::new(notify::withdraw(app.clone())),
        show_requests: Box::new(tray::about_requests(app.clone())),
        open_clipboard: Box::new(clipboard::open),
        can_paste: panel::can_paste(),
        start_by_itself: Box::new(login::by_itself(app.clone(), Arc::clone(&choice))),
        linked: Box::new(update::about(app.clone())),
        keys_changed: Box::new(panel::shortcut::about(app.clone())),
        use_cameras: Box::new(use_cameras),
    });
    let settings = desktop.settings();
    words::speak(settings.language);
    let comes_back = comeback.take();
    app.manage(Arc::clone(&desktop));
    app.manage(Updates::start(app, &folder, &desktop));
    app.manage(comeback);
    app.manage(choice);
    app.manage(Questions::default());
    app.manage(Leaving::default());
    app.manage(Downloads::default());
    app.manage(Errands::load()?);
    app.manage(ToSend::new(app.path().app_cache_dir()?.join("to-send")));
    app.manage(Page::new(
        MainWindow::new(app.clone(), Arc::clone(&desktop)),
        window::REST,
    ));
    app.manage(Panel::new(app.clone(), Arc::clone(&desktop)));
    app.on_menu_event(menu::choose);
    #[cfg(target_os = "macos")]
    menu::create(app)?;
    tray::create(app, settings.tray)?;
    panel::shortcut::follow(app);
    if comes_back || !window::starts_hidden(env::args_os()) {
        let window = window::create(app, &settings, None)?;
        window::bring_forward(&window)?;
    }
    let folder = env::current_dir().unwrap_or_default();
    let files = to_send::named_at_start(env::args_os(), &folder, comes_back);
    to_send::offer(app, files);
    #[cfg(target_os = "macos")]
    {
        finder::listen(app);
        covered::listen(app);
    }
    Ok(())
}

fn tsyn() -> error::Result<PathBuf> {
    let program = env::current_exe().map_err(error::Error::OwnProgram)?;
    Ok(program.with_file_name(format!("tsyn{EXE_SUFFIX}")))
}

fn handle(app: &AppHandle, event: RunEvent) {
    let Some(desktop) = app.try_state::<Arc<Desktop>>() else {
        return;
    };
    if matches!(event, RunEvent::Exit) {
        block_on(desktop.end_programs());
        #[cfg(target_os = "linux")]
        dead_page::end_every_one(app);
        update::leave(app);
    }
    #[cfg(not(target_os = "linux"))]
    camera::handle(app, &event);
    panel::handle(app, &event);
    session_window::handle(app, &event);
    window::handle(app, &event, || desktop.settings().tray);
}
