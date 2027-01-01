use std::{ffi::OsStr, sync::Arc, time::Duration};

use tauri::{
    AppHandle, Manager, RunEvent, Theme as WindowTheme, Url, WebviewUrl, WebviewWindow,
    WebviewWindowBuilder, WindowEvent,
    utils::config::WindowConfig,
    webview::{Color, NewWindowResponse, PageLoadEvent, PermissionKind, PermissionResponse},
};
use tauri_plugin_opener::OpenerExt;

use crate::{
    address::{Destination, destination},
    desktop::Desktop,
    downloads::Downloads,
    error::Result,
    leaving,
    page::Page,
    panel::{self, Panel},
    screen,
    settings::{Settings, Theme},
    stage,
};

pub const LABEL: &str = "main";
pub const LOOKED_AT: &str = "looked-at";
pub const REST: Duration = Duration::from_mins(10);
pub const HIDDEN: &str = "--hidden";
const SHOWN_BESIDE: &str = "show";
const RULE_BESIDE: &str = "rule";
const TAB: &str = "tab";
const CHAT: &str = "/message";
const LISTS_WITH_TABS: [&str; 3] = ["/agents", "/crons", "/storage"];

pub fn create(app: &AppHandle, settings: &Settings, address: Option<Url>) -> Result<WebviewWindow> {
    let mut config = config(app, LABEL)?;
    let page = page_address(app)?;
    if let Some(address) = address.filter(|address| destination(address, &page) == Destination::App)
    {
        config.url = WebviewUrl::External(address);
    }
    let window = build(app, &config, settings)?;
    #[cfg(target_os = "macos")]
    crate::mac_window::keep_its_place(&window)?;
    Ok(window)
}

pub fn build(app: &AppHandle, config: &WindowConfig, settings: &Settings) -> Result<WebviewWindow> {
    let page = page_address(app)?;
    let navigating = (app.clone(), page.clone());
    let opening = (app.clone(), page);
    let window = WebviewWindowBuilder::from_config(app, config)?
        .theme(fixed(settings.theme))
        .initialization_script(format!("window.name = '{}'", config.label))
        .on_navigation(move |url| follow(&navigating.0, url, &navigating.1))
        .on_new_window(move |url, _| {
            leave_to_the_browser(&opening.0, &url, &opening.1);
            NewWindowResponse::Deny
        })
        .on_page_load(|window, load| {
            if load.event() == PageLoadEvent::Started {
                #[cfg(target_os = "macos")]
                crate::page_ends::note_a_load(window.app_handle(), window.label());
                stage::forget_files(window.app_handle(), window.label());
            }
        })
        .on_download(|webview, event| {
            let app = webview.app_handle();
            app.state::<Downloads>().follow(app, event);
            true
        })
        .on_permission_request(|_, kind| may_have(kind))
        .on_document_title_changed(|window, title| name(&window, &title))
        .build()?;
    window.set_zoom(settings.zoom())?;
    window.set_background_color(Some(background(window.theme()?)))?;
    #[cfg(target_os = "linux")]
    crate::dead_page::load_again(&window)?;
    Ok(window)
}

pub fn may_have(kind: PermissionKind) -> PermissionResponse {
    match kind {
        PermissionKind::ClipboardRead => PermissionResponse::Default,
        _ => PermissionResponse::Deny,
    }
}

fn name(window: &WebviewWindow, title: &str) {
    if let Err(error) = window.set_title(title) {
        log::warn!("the window could not take the name of its page: {error}");
    }
}

pub fn config(app: &AppHandle, label: &str) -> Result<WindowConfig> {
    let windows = &app.config().app.windows;
    let config = windows.iter().find(|window| window.label == label);
    Ok(config.cloned().ok_or(tauri::Error::WindowNotFound)?)
}

pub fn show(app: &AppHandle) {
    if let Some(page) = app.try_state::<Page>() {
        page.show();
    }
}

pub fn bring_forward(window: &WebviewWindow) -> tauri::Result<()> {
    window.show()?;
    window.unminimize()?;
    window.set_focus()
}

pub fn set_size(app: &AppHandle, settings: &Settings) {
    for window in besides_the_panel(app) {
        if let Err(error) = window.set_zoom(settings.zoom()) {
            log::warn!("a window kept the size it had: {error}");
        }
    }
}

pub fn set_theme(window: &WebviewWindow, theme: Theme) -> Result<()> {
    window.set_theme(fixed(theme))?;
    window.set_background_color(Some(background(window.theme()?)))?;
    Ok(())
}

pub fn fills_a_mac_screen(window: &WebviewWindow) -> bool {
    cfg!(target_os = "macos") && window.is_fullscreen().unwrap_or_default()
}

pub fn all(app: &AppHandle) -> impl Iterator<Item = WebviewWindow> {
    app.webview_windows().into_values()
}

pub fn besides_the_panel(app: &AppHandle) -> impl Iterator<Item = WebviewWindow> {
    all(app).filter(|window| ![panel::LABEL, LOOKED_AT].contains(&window.label()))
}

pub fn in_front(app: &AppHandle) -> Option<WebviewWindow> {
    besides_the_panel(app).find(|window| {
        window.is_visible().unwrap_or_default() && window.is_focused().unwrap_or_default()
    })
}

pub fn to_ask_in(app: &AppHandle) -> Option<WebviewWindow> {
    let is_shown = |window: &WebviewWindow| window.is_visible().unwrap_or_default();
    in_front(app)
        .or_else(|| main_or_another(app, is_shown))
        .or_else(|| main_or_another(app, is_put_away))
}

fn main_or_another(
    app: &AppHandle,
    is_right: impl Fn(&WebviewWindow) -> bool,
) -> Option<WebviewWindow> {
    app.get_webview_window(LABEL)
        .filter(&is_right)
        .or_else(|| besides_the_panel(app).find(&is_right))
}

pub fn is_put_away(window: &WebviewWindow) -> bool {
    #[cfg(target_os = "macos")]
    if crate::mac_window::is_app_hidden(window) {
        return true;
    }
    window.is_minimized().unwrap_or_default()
}

pub fn pages_in_front(app: &AppHandle) -> Option<Vec<String>> {
    let address = in_front(app)?.url().ok()?;
    Some(pages_at(&address))
}

fn pages_at(address: &Url) -> Vec<String> {
    let page = address.path();
    let named = |wanted: &str| {
        address
            .query_pairs()
            .find(|(name, _)| name == wanted)
            .map(|(_, value)| value)
    };
    let beside = named(SHOWN_BESIDE).map(|item| format!("{page}/{item}"));
    let rule = named(RULE_BESIDE).map(|rule| format!("/rules/{rule}"));
    let is_covered = (page == CHAT && beside.is_some())
        || (LISTS_WITH_TABS.contains(&page) && named(TAB).is_some());
    let list = (!is_covered).then(|| page.to_owned());
    [list, beside, rule].into_iter().flatten().collect()
}

pub fn starts_hidden(arguments: impl IntoIterator<Item = impl AsRef<OsStr>>) -> bool {
    arguments
        .into_iter()
        .any(|argument| argument.as_ref() == HIDDEN)
}

pub fn closing_quits(tray: bool, has_dock: bool) -> bool {
    !tray && !has_dock
}

pub fn handle(app: &AppHandle, event: &RunEvent, tray: impl Fn() -> bool) {
    match event {
        RunEvent::WindowEvent {
            label,
            event: WindowEvent::CloseRequested { api, .. },
            ..
        } if label == LABEL => {
            api.prevent_close();
            if closing_quits(tray(), cfg!(target_os = "macos")) {
                leaving::quit(app);
            } else {
                app.state::<Page>().hide();
            }
        }
        RunEvent::WindowEvent {
            label,
            event: WindowEvent::Focused(true),
            ..
        } if label == LABEL => look_for_screens(app),
        RunEvent::WindowEvent {
            label,
            event: WindowEvent::ThemeChanged(theme),
            ..
        } => follow_system(app, label, *theme),
        RunEvent::ExitRequested {
            code: None, api, ..
        } if app.state::<Page>().is_resting() || app.state::<Panel>().is_resting() => {
            api.prevent_exit();
        }
        #[cfg(target_os = "macos")]
        RunEvent::Reopen { .. } => show(app),
        _ => {}
    }
}

fn look_for_screens(app: &AppHandle) {
    if let Some(desktop) = app.try_state::<Arc<Desktop>>() {
        desktop.set_screens(screen::openable());
    }
}

pub fn page_address(app: &AppHandle) -> Result<Url> {
    if tauri::is_dev()
        && let Some(address) = &app.config().build.dev_url
    {
        return Ok(address.clone());
    }
    let address = if cfg!(windows) {
        "http://tauri.localhost"
    } else {
        "tauri://localhost"
    };
    Ok(Url::parse(address).map_err(tauri::Error::InvalidUrl)?)
}

fn shows_page_of_agent(app: &AppHandle, url: &Url) -> bool {
    app.try_state::<Arc<Desktop>>()
        .is_some_and(|desktop| desktop.settings().shows_page_of_agent(url))
}

fn follow(app: &AppHandle, url: &Url, page: &Url) -> bool {
    if shows_page_of_agent(app, url) {
        return true;
    }
    match destination(url, page) {
        Destination::App => true,
        Destination::Browser => {
            open_in_browser(app, url);
            false
        }
        Destination::Nowhere => false,
    }
}

pub fn leave_to_the_browser(app: &AppHandle, url: &Url, page: &Url) {
    if destination(url, page) == Destination::Browser {
        open_in_browser(app, url);
    }
}

pub fn open_in_browser(app: &AppHandle, url: &Url) {
    if let Err(error) = app.opener().open_url(url.as_str(), None::<&str>) {
        log::error!("a link could not be opened: {error}");
    }
}

pub fn fixed(theme: Theme) -> Option<WindowTheme> {
    match theme {
        Theme::System => None,
        Theme::Dark => Some(WindowTheme::Dark),
        Theme::Light => Some(WindowTheme::Light),
    }
}

fn follow_system(app: &AppHandle, label: &str, theme: WindowTheme) {
    if let Some(window) = app.get_webview_window(label)
        && let Err(error) = window.set_background_color(Some(background(theme)))
    {
        log::warn!("the window could not follow the theme of the system: {error}");
    }
}

fn background(theme: WindowTheme) -> Color {
    match theme {
        WindowTheme::Light => Color(0xf4, 0xf5, 0xf9, 0xff),
        _ => Color(0x0e, 0x0f, 0x13, 0xff),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_window_always_has_a_way_back() {
        assert!(!closing_quits(true, false), "the tray icon opens it again");
        assert!(!closing_quits(false, true), "the Dock opens it again");
        assert!(closing_quits(false, false), "nothing would open it again");
    }

    #[test]
    fn no_page_gets_the_camera_or_the_microphone() {
        for kind in [
            PermissionKind::Camera,
            PermissionKind::Microphone,
            PermissionKind::DisplayCapture,
        ] {
            assert!(matches!(may_have(kind), PermissionResponse::Deny));
        }
    }

    #[test]
    fn only_the_start_at_login_is_hidden() {
        assert!(starts_hidden(["tsynapse", "--hidden"]));
        assert!(!starts_hidden(["tsynapse"]));
        assert!(!starts_hidden(["tsynapse", "--hidden=no"]));
    }

    #[test]
    fn what_is_open_beside_its_list_counts_as_its_own_page() {
        for (address, pages) in [
            ("/message", vec!["/message"]),
            ("/message?show=desk", vec!["/message/desk"]),
            ("/agents/s1?tab=now", vec!["/agents/s1"]),
            ("/agents?show=s1", vec!["/agents", "/agents/s1"]),
            ("/agents?tab=archive&show=s1", vec!["/agents/s1"]),
            (
                "/devices?show=desk&tab=settings",
                vec!["/devices", "/devices/desk"],
            ),
            ("/crons?tab=rules&rule=r1", vec!["/rules/r1"]),
            ("/storage?tab=sent", vec![]),
        ] {
            let whole = Url::parse(&format!("tauri://localhost{address}")).unwrap();
            assert_eq!(pages_at(&whole), pages, "{address}");
        }
    }
}
