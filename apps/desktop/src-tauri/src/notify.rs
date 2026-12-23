use tauri::{AppHandle, Wry, async_runtime::spawn_blocking};
use tauri_plugin_notification::{NotificationBuilder, NotificationExt};

use crate::{
    click,
    error::Result,
    node::{About, Message},
    text::shorten,
    window,
};

const LONGEST_TITLE: usize = 100;
const LONGEST_BODY: usize = 400;
const BODY_IS_MARKUP: bool = cfg!(all(unix, not(target_os = "macos")));

pub fn about(app: AppHandle) -> impl Fn(Message) + Send + Sync + 'static {
    click::listen(&app);
    move |message| {
        let app = app.clone();
        spawn_blocking(move || {
            if window::path_in_front(&app).is_some_and(|path| is_on_screen(&path, &message)) {
                return;
            }
            if let Err(error) = show_message(&app, message) {
                log::error!("a message could not be shown: {error}");
            }
        });
    }
}

fn is_on_screen(path: &str, message: &Message) -> bool {
    let Some(about) = &message.about else {
        return false;
    };
    has_a_line_on_every_page(about)
        || page_of(about).is_some_and(|page| {
            path.strip_prefix(page)
                .is_some_and(|rest| rest.is_empty() || rest.starts_with('/'))
        })
}

fn has_a_line_on_every_page(about: &About) -> bool {
    about.names("approvalId")
}

fn page_of(about: &About) -> Option<&'static str> {
    match about.category.as_str() {
        "agents" => Some("/agents"),
        "devices" => Some("/devices"),
        "files" => Some("/storage"),
        "jobs" => Some("/crons"),
        "note" => Some("/message"),
        "notification" => Some("/notifications"),
        _ => None,
    }
}

fn show_message(app: &AppHandle, message: Message) -> Result<()> {
    let Message { title, body, about } = message;
    click::show(app, &title, &body, about)
}

pub fn show(app: &AppHandle, title: &str, body: &str) -> Result<()> {
    builder(app, title, body).show()?;
    Ok(())
}

pub fn builder(app: &AppHandle, title: &str, body: &str) -> NotificationBuilder<Wry> {
    let (title, body) = texts(title, body);
    app.notification().builder().title(title).body(body)
}

pub fn texts(title: &str, body: &str) -> (String, String) {
    (
        one_line(title, LONGEST_TITLE),
        body_text(body, BODY_IS_MARKUP),
    )
}

fn body_text(text: &str, is_markup: bool) -> String {
    let text = one_line(text, LONGEST_BODY);
    if !is_markup {
        return text;
    }
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
}

fn one_line(text: &str, longest: usize) -> String {
    let words = text.split_whitespace().collect::<Vec<_>>().join(" ");
    shorten(&words, longest)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_notification_is_short_and_on_one_line() {
        assert_eq!(one_line("  Two\n\nlines\t", 100), "Two lines");
        let long = one_line(&"ө".repeat(1000), LONGEST_BODY);
        assert_eq!(long.chars().count(), LONGEST_BODY);
        assert!(long.ends_with('…'));
    }

    #[test]
    fn a_message_is_left_out_only_when_the_page_in_front_shows_it() {
        let about = |json: &str| Message {
            title: "A".into(),
            body: "b".into(),
            about: serde_json::from_str(json).unwrap(),
        };
        let note = about(r#"{"category":"note","noteId":"n1"}"#);
        assert!(is_on_screen("/message", &note));
        assert!(!is_on_screen("/messages", &note));
        assert!(!is_on_screen("/notifications", &note));
        let session = about(r#"{"category":"agents","sessionId":"s1"}"#);
        assert!(is_on_screen("/agents/s1", &session));
        assert!(!is_on_screen("/", &session));
        let request = about(r#"{"category":"agents","approvalId":"q1"}"#);
        assert!(is_on_screen("/message", &request));
        assert!(!is_on_screen("/", &about(r#"{"category":"received"}"#)));
        assert!(!is_on_screen("/message", &about("null")));
    }

    #[test]
    fn a_message_cannot_bring_its_own_links_and_pictures() {
        let body = "a < b & <a href=\"https://example.com\">your bank</a>";
        assert_eq!(body_text(body, false), body);
        assert_eq!(
            body_text(body, true),
            "a &lt; b &amp; &lt;a href=\"https://example.com\"&gt;your bank&lt;/a&gt;"
        );
        let long = body_text(&"<".repeat(1000), true);
        assert!(long.starts_with("&lt;&lt;") && long.ends_with("&lt;…"));
    }
}
