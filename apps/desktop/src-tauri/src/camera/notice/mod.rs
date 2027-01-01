#[cfg(any(windows, test))]
mod seen;
#[cfg_attr(target_os = "macos", path = "mac.rs")]
#[cfg_attr(windows, path = "windows.rs")]
mod system;

use std::{
    sync::{
        Arc, Mutex, MutexGuard, PoisonError,
        atomic::{AtomicBool, Ordering},
    },
    time::{Duration, Instant},
};

use tauri::{
    AppHandle, LogicalPosition, LogicalSize, Manager, UriSchemeContext, Url, WebviewUrl,
    WebviewWindow, WebviewWindowBuilder, Wry,
    async_runtime::spawn,
    http::{Request, Response, StatusCode, header},
    webview::{NewWindowResponse, PageLoadEvent},
};
use tokio::{
    sync::{Mutex as Turn, watch},
    time::timeout,
};

use super::{Cameras, talk::Looker};
use crate::{
    desktop::Desktop,
    error::Result,
    panel::place::{Area, beside},
    stage::is_gone_soon,
    window::{LOOKED_AT, fixed, may_have},
    words::{LookedAt, words},
};

pub const SCHEME: &str = "looked-at";
const STOP: &str = "/stop";
const PAGE_LOADS: Duration = Duration::from_secs(3);
const WIDTH: f64 = 340.0;
const AROUND: f64 = 76.0;
const EACH_LOOKER: f64 = 48.0;
const RULES: &str = "default-src 'none'; style-src 'unsafe-inline'";

struct Page {
    number: u64,
    text: String,
}

pub struct Notice {
    app: AppHandle,
    page: Mutex<Option<Page>>,
    last_number: Mutex<u64>,
    loaded: watch::Sender<u64>,
    turn: Turn<()>,
    pub last_gone: LastGone,
}

#[derive(Default)]
pub struct LastGone(AtomicBool);

impl LastGone {
    pub fn note(&self, label: &str) {
        self.0.store(label == LOOKED_AT, Ordering::SeqCst);
    }

    pub fn was_the_message(&self) -> bool {
        self.0.load(Ordering::SeqCst)
    }
}

impl Notice {
    pub fn new(app: AppHandle) -> Self {
        Self {
            app,
            page: Mutex::default(),
            last_number: Mutex::default(),
            loaded: watch::Sender::default(),
            turn: Turn::default(),
            last_gone: LastGone::default(),
        }
    }

    pub async fn show(&self, lookers: &[Looker]) -> Result<()> {
        let began = Instant::now();
        let step = |what: &str| {
            let passed = began.elapsed().as_millis();
            log::info!("the message about the camera: {what} after {passed} ms");
        };
        let _turn = self.turn.lock().await;
        let number = self.write(text(&words().looked_at, lookers));
        let address = address_of(number, cfg!(windows));
        let address = Url::parse(&address).map_err(tauri::Error::InvalidUrl)?;
        let size = LogicalSize::new(WIDTH, height(lookers.len()));
        if self.window().is_some_and(|window| !is_seen(&window)) {
            self.close().await?;
            step("the one that nobody saw is closed");
        }
        let window = match self.window() {
            Some(window) => {
                window.set_size(size)?;
                window.navigate(address)?;
                window
            }
            None => {
                step("a window is asked for");
                self.create(address, size).await?
            }
        };
        step("the window is there");
        let mut loaded = self.loaded.subscribe();
        let is_loaded = loaded.wait_for(|loaded| *loaded == number);
        if timeout(PAGE_LOADS, is_loaded).await.is_err() {
            step("the page did not load");
            return Err(tauri::Error::FailedToReceiveMessage.into());
        }
        step("the page is loaded");
        system::bring_forward(&window).await?;
        step("it is in front");
        Ok(())
    }

    pub fn is_shown(&self) -> bool {
        self.page().is_some() && self.window().is_some_and(|window| is_seen(&window))
    }

    pub fn take_away(self: &Arc<Self>) {
        if self.page().take().is_none() {
            return;
        }
        let notice = Arc::clone(self);
        spawn(async move {
            let _turn = notice.turn.lock().await;
            if notice.page().is_none()
                && let Err(error) = notice.close().await
            {
                log::error!("the message about the camera could not be closed: {error}");
            }
        });
    }

    async fn create(&self, address: Url, size: LogicalSize<f64>) -> Result<WebviewWindow> {
        let theme = self.app.state::<Arc<Desktop>>().settings().theme;
        let (app, loaded) = (self.app.clone(), self.loaded.clone());
        let builder =
            WebviewWindowBuilder::new(&self.app, LOOKED_AT, WebviewUrl::CustomProtocol(address))
                .title(words().looked_at.title)
                .inner_size(size.width, size.height)
                .resizable(false)
                .minimizable(false)
                .maximizable(false)
                .always_on_top(true)
                .visible_on_all_workspaces(true)
                .accept_first_mouse(true)
                .focused(false)
                .visible(false)
                .theme(fixed(theme))
                .on_navigation(move |address| {
                    if address.path() == STOP {
                        app.state::<Arc<Cameras>>().stop();
                    }
                    number_of(address.path()).is_some()
                })
                .on_new_window(|_, _| NewWindowResponse::Deny)
                .on_permission_request(|_, kind| may_have(kind))
                .on_page_load(move |_, load| {
                    let number = number_of(load.url().path());
                    if let (PageLoadEvent::Finished, Some(number)) = (load.event(), number) {
                        loaded.send_replace(number);
                    }
                });
        let window = builder.build()?;
        system::prepare(&window).await?;
        put_into_the_corner(&window, size)?;
        Ok(window)
    }

    async fn close(&self) -> Result<()> {
        let Some(window) = self.window() else {
            return Ok(());
        };
        system::let_go(&window).await?;
        window.destroy()?;
        drop(window);
        is_gone_soon(&self.app, LOOKED_AT).await;
        Ok(())
    }

    fn write(&self, text: String) -> u64 {
        let mut last = self
            .last_number
            .lock()
            .unwrap_or_else(PoisonError::into_inner);
        *last += 1;
        *self.page() = Some(Page {
            number: *last,
            text,
        });
        *last
    }

    fn window(&self) -> Option<WebviewWindow> {
        self.app.get_webview_window(LOOKED_AT)
    }

    fn page(&self) -> MutexGuard<'_, Option<Page>> {
        self.page.lock().unwrap_or_else(PoisonError::into_inner)
    }

    fn text_of(&self, number: u64) -> Option<String> {
        let page = self.page();
        let page = page.as_ref().filter(|page| page.number == number);
        page.map(|page| page.text.clone())
    }
}

pub fn serve(context: UriSchemeContext<'_, Wry>, request: Request<Vec<u8>>) -> Response<Vec<u8>> {
    let cameras = context.app_handle().try_state::<Arc<Cameras>>();
    let text = number_of(request.uri().path())
        .filter(|_| context.webview_label() == LOOKED_AT)
        .and_then(|number| cameras?.notice.text_of(number));
    let Some(text) = text else {
        let mut nothing = Response::default();
        *nothing.status_mut() = StatusCode::NOT_FOUND;
        return nothing;
    };
    Response::builder()
        .header(header::CONTENT_TYPE, "text/html; charset=utf-8")
        .header(header::CONTENT_SECURITY_POLICY, RULES)
        .header(header::CACHE_CONTROL, "no-store")
        .body(text.into_bytes())
        .unwrap_or_default()
}

fn is_seen(window: &WebviewWindow) -> bool {
    let is_visible = window.is_visible().unwrap_or_default();
    let is_minimized = window.is_minimized().unwrap_or(true);
    if !is_visible || is_minimized {
        log::info!("the message is visible: {is_visible}, minimized: {is_minimized}");
        return false;
    }
    system::is_in_front_of_somebody(window)
}

fn address_of(number: u64, is_windows: bool) -> String {
    if is_windows {
        format!("http://{SCHEME}.localhost/{number}")
    } else {
        format!("{SCHEME}://localhost/{number}")
    }
}

fn number_of(path: &str) -> Option<u64> {
    path.strip_prefix('/')?.parse().ok()
}

fn height(lookers: usize) -> f64 {
    let lookers = u32::try_from(lookers).unwrap_or(u32::MAX);
    AROUND + EACH_LOOKER * f64::from(lookers.clamp(1, 3))
}

fn put_into_the_corner(window: &WebviewWindow, size: LogicalSize<f64>) -> Result<()> {
    let Some(monitor) = window.primary_monitor()? else {
        return Ok(());
    };
    let scale = monitor.scale_factor();
    let area = monitor.work_area();
    let area = Area {
        left: f64::from(area.position.x) / scale,
        top: f64::from(area.position.y) / scale,
        width: f64::from(area.size.width) / scale,
        height: f64::from(area.size.height) / scale,
    };
    let corner = (area.left + area.width, area.top);
    let (left, top) = beside(corner, area, (size.width, size.height));
    let place = LogicalPosition::new(left, top);
    if cfg!(target_os = "macos") {
        window.set_position(place)?;
    } else {
        window.set_position(place.to_physical::<f64>(scale))?;
    }
    Ok(())
}

fn text(words: &LookedAt, lookers: &[Looker]) -> String {
    let lines: Vec<_> = lookers
        .iter()
        .map(|Looker { login, device }| {
            let device = (!device.is_empty()).then(|| named(device));
            (words.looks)(&named(login), device.as_deref())
        })
        .collect();
    let lines = lines.join("</p><p>");
    let (title, stop) = (words.title, words.stop);
    format!(
        include_str!("page.html"),
        title = title,
        lines = lines,
        address = STOP,
        stop = stop
    )
}

fn named(name: &str) -> String {
    let name = name.replace('&', "&amp;").replace('<', "&lt;");
    format!("<bdi>{name}</bdi>")
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::words::Language;

    fn looker(login: &str, device: &str) -> Looker {
        Looker {
            login: login.into(),
            device: device.into(),
        }
    }

    #[test]
    fn the_message_names_everybody_who_looks() {
        for language in [Language::English, Language::Mongolian] {
            let words = &language.words().looked_at;
            let page = text(words, &[looker("ann", "phone"), looker("ben", "")]);
            for part in ["ann", "phone", "ben", words.stop, r#"href="/stop""#] {
                assert!(page.contains(part), "{part}: {page}");
            }
            assert_eq!(page.matches("<p>").count(), 2);
            assert!(!page.contains("<bdi></bdi>"), "{page}");
        }
    }

    #[test]
    fn a_name_cannot_change_the_message() {
        let name = r"</p><style>p{display:none}</style>&lt;";
        let page = text(&Language::English.words().looked_at, &[looker(name, name)]);
        assert!(page.contains("&lt;/p>&lt;style>"));
        assert!(page.contains("&amp;lt;"));
        assert_eq!(page.matches("<style>").count(), 1);
    }

    #[test]
    fn each_system_finds_the_page_at_its_own_address() {
        assert_eq!(address_of(2, true), "http://looked-at.localhost/2");
        assert_eq!(address_of(2, false), "looked-at://localhost/2");
        for is_windows in [true, false] {
            let address = Url::parse(&address_of(2, is_windows)).unwrap();
            assert_eq!(number_of(address.path()), Some(2));
            assert_eq!(address.join(STOP).unwrap().path(), STOP);
        }
    }

    #[test]
    fn the_app_ends_with_its_last_window_but_not_with_the_message() {
        let last = LastGone::default();
        assert!(!last.was_the_message());
        last.note(LOOKED_AT);
        assert!(last.was_the_message());
        last.note("main");
        assert!(!last.was_the_message());
    }

    #[test]
    fn only_the_message_itself_is_followed() {
        assert_eq!(number_of("/12"), Some(12));
        for other in ["/", "/stop", "/12/3", "/-1", "", "12"] {
            assert_eq!(number_of(other), None, "{other}");
        }
    }
}
