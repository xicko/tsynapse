use tauri::{
    AppHandle, Manager, Wry,
    menu::{MenuEvent, MenuItem, MenuItemBuilder},
};

use crate::{
    errand::{Entry, Errands},
    error::Result,
    leaving,
    panel::{self, Part},
    window, words,
};

pub const OPEN: &str = "open";
pub const PANEL: &str = "panel";
pub const COPIED: &str = "copied texts";
pub const QUIT: &str = "quit";
const RELOAD: &str = "reload";
#[cfg(target_os = "macos")]
const CLOSE: &str = "close";

pub fn item(app: &AppHandle, errand: &Entry, with_keys: bool) -> Result<MenuItem<Wry>> {
    let mut item = MenuItemBuilder::with_id(&errand.id, errand.title(words::spoken()));
    if let Some(key) = errand.key.as_ref().filter(|_| with_keys) {
        item = item.accelerator(format!("CmdOrCtrl+{key}"));
    }
    Ok(item.build(app)?)
}

pub fn choose(app: &AppHandle, event: MenuEvent) {
    match event.id().as_ref() {
        OPEN => window::show(app),
        PANEL => panel::toggle(app, Part::Now),
        COPIED => panel::toggle(app, Part::Copied),
        QUIT => leaving::quit(app),
        RELOAD => leaving::reload(app),
        #[cfg(target_os = "macos")]
        CLOSE => close(app),
        id => {
            let errands = app.state::<Errands>();
            let is_done = errands.stays_in_window(id)
                && window::in_front(app).is_some_and(|front| errands.send_to(front.label(), id));
            if errands.knows(id) && !is_done {
                window::show(app);
                errands.send(id);
            }
        }
    }
}

#[cfg(not(target_os = "macos"))]
pub fn rename(_: &AppHandle) -> Result<()> {
    Ok(())
}

#[cfg(target_os = "macos")]
pub use create as rename;

#[cfg(target_os = "macos")]
fn close(app: &AppHandle) {
    use tauri::async_runtime;

    use crate::stage;

    let mut windows = app.webview_windows().into_values();
    let Some(in_front) = windows.find(|window| window.is_focused().unwrap_or_default()) else {
        return;
    };
    async_runtime::spawn(async move {
        if in_front.label() == window::LABEL && stage::closed_a_view(&in_front).await {
            return;
        }
        if let Err(error) = in_front.close() {
            log::error!("the window could not be closed: {error}");
        }
    });
}

#[cfg(target_os = "macos")]
pub fn create(app: &AppHandle) -> Result<()> {
    use tauri::menu::{
        AboutMetadata, HELP_SUBMENU_ID, MenuBuilder, SubmenuBuilder, WINDOW_SUBMENU_ID,
    };

    let words = words::words();
    let names = &words.menu;
    let errands = app.state::<Errands>();
    let list = &errands.menu;
    let about = AboutMetadata {
        name: Some(app.package_info().name.clone()),
        version: Some(app.package_info().version.to_string()),
        ..AboutMetadata::default()
    };
    let quit = MenuItemBuilder::with_id(QUIT, words.quit)
        .accelerator("CmdOrCtrl+Q")
        .build(app)?;
    let program = SubmenuBuilder::new(app, &app.package_info().name)
        .about_with_text(names.about, Some(about))
        .separator()
        .item(&item(app, &list.settings, true)?)
        .separator()
        .services_with_text(names.services)
        .separator()
        .hide_with_text(names.hide)
        .hide_others_with_text(names.hide_others)
        .show_all_with_text(names.show_all)
        .separator()
        .item(&quit)
        .build()?;
    let mut file = SubmenuBuilder::new(app, names.file);
    for new in &list.new {
        file = file.item(&item(app, new, true)?);
    }
    let close = MenuItemBuilder::with_id(CLOSE, names.close)
        .accelerator("CmdOrCtrl+W")
        .build(app)?;
    let edit = SubmenuBuilder::new(app, names.edit)
        .undo_with_text(names.undo)
        .redo_with_text(names.redo)
        .separator()
        .cut_with_text(names.cut)
        .copy_with_text(names.copy)
        .paste_with_text(names.paste)
        .select_all_with_text(names.select_all)
        .build()?;
    let mut view = SubmenuBuilder::new(app, names.view);
    for part in &list.view {
        view = view.item(&item(app, part, true)?);
    }
    let reload = MenuItemBuilder::with_id(RELOAD, names.reload)
        .accelerator("CmdOrCtrl+R")
        .build(app)?;
    view = view.separator();
    for size in &list.size {
        view = view.item(&item(app, size, true)?);
    }
    let mut pages = SubmenuBuilder::new(app, names.go)
        .item(&item(app, &list.back, true)?)
        .separator();
    for page in &list.pages {
        pages = pages.item(&item(app, page, true)?);
    }
    let windows = SubmenuBuilder::with_id(app, WINDOW_SUBMENU_ID, names.window)
        .minimize_with_text(names.minimize)
        .maximize_with_text(names.zoom)
        .separator()
        .bring_all_to_front_with_text(names.all_to_front)
        .build()?;
    let help = SubmenuBuilder::with_id(app, HELP_SUBMENU_ID, names.help)
        .item(&item(app, &list.help, true)?)
        .build()?;
    let menu = MenuBuilder::new(app)
        .item(&program)
        .item(&file.separator().item(&close).build()?)
        .item(&edit)
        .item(
            &view
                .separator()
                .item(&reload)
                .separator()
                .fullscreen_with_text(names.full_screen)
                .build()?,
        )
        .item(&pages.build()?)
        .item(&windows)
        .item(&help)
        .build()?;
    app.set_menu(menu)?;
    Ok(())
}
