use tauri::{AppHandle, Manager, async_runtime::spawn_blocking};
use tauri_plugin_notification::NotificationExt;

use crate::{
    click,
    error::Result,
    node::{About, Message, Reading},
    shown::{Card, Gone, Shown},
    text::shorten,
    window,
};

const LONGEST_TITLE: usize = 100;
const LONGEST_BODY: usize = 400;
const NOTE: &str = "note";
const EVERYONE: &str = "/message";
const BODY_IS_MARKUP: bool = cfg!(all(unix, not(target_os = "macos")));

pub fn about(app: AppHandle) -> impl Fn(Message) + Send + Sync + 'static {
    app.manage(Shown::default());
    click::listen(&app);
    move |message| {
        let app = app.clone();
        let Message {
            name,
            title,
            body,
            about,
        } = message;
        let (title, body) = texts(&title, &body);
        let (card, replaced) = app.state::<Shown>().add(name, title, body);
        spawn_blocking(move || {
            if let Some(replaced) = &replaced {
                take_away(&app, &card.name, Some(replaced));
            }
            show_message(&app, &card, about);
        });
    }
}

pub fn withdraw(app: AppHandle) -> impl Fn(Vec<String>) + Send + Sync + 'static {
    move |names| {
        let shown = app.state::<Shown>();
        let gone: Vec<_> = names.iter().map(|name| shown.take(name)).collect();
        let app = app.clone();
        spawn_blocking(move || {
            for (name, gone) in names.iter().zip(&gone) {
                take_away(&app, name, gone.as_ref());
            }
        });
    }
}

fn take_away(app: &AppHandle, name: &str, gone: Option<&Gone>) {
    if let Err(error) = click::take_away(app, name, gone) {
        log::debug!("a message was not taken away: {error}");
    }
}

fn show_message(app: &AppHandle, card: &Card, about: Option<About>) {
    let is_in_front = window::path_in_front(app)
        .zip(about.as_ref())
        .is_some_and(|(path, about)| is_on_screen(&path, about));
    let shown = app.state::<Shown>();
    if is_in_front && shown.end(card) {
        click::say_read(app, Reading::Closed(&card.name));
    }
    if !shown.has(card) {
        return;
    }
    if let Err(error) = click::show(app, card, about) {
        log::error!("a message could not be shown: {error}");
    }
}

fn is_on_screen(path: &str, about: &About) -> bool {
    if about.category == NOTE {
        return is_chat(path, about.chat_with());
    }
    has_a_line_on_every_page(about)
        || pages_of(about).iter().any(|page| {
            path.strip_prefix(page)
                .is_some_and(|rest| rest.is_empty() || rest.starts_with('/'))
        })
}

fn is_chat(path: &str, with: Option<&str>) -> bool {
    path.strip_prefix(EVERYONE).is_some_and(|rest| {
        with.map_or(rest.is_empty(), |device| {
            rest.strip_prefix('/') == Some(device)
        })
    })
}

fn has_a_line_on_every_page(about: &About) -> bool {
    about.names("approvalId")
}

fn pages_of(about: &About) -> &'static [&'static str] {
    match about.category.as_str() {
        "agents" => &["/agents"],
        "clipboard" => &["/copied"],
        "devices" => &["/devices"],
        "files" => &["/storage"],
        "jobs" => &["/jobs", "/crons"],
        "notification" => &["/notifications"],
        "rules" => &["/rules", "/crons"],
        _ => &[],
    }
}

pub fn show(app: &AppHandle, title: &str, body: &str) -> Result<()> {
    let (title, body) = texts(title, body);
    app.notification()
        .builder()
        .title(title)
        .body(body)
        .show()?;
    Ok(())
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
        let about = |json: &str| serde_json::from_str::<About>(json).unwrap();
        let note = about(r#"{"category":"note","noteId":"n1"}"#);
        assert!(is_on_screen("/message", &note));
        assert!(!is_on_screen("/messages", &note));
        assert!(!is_on_screen("/notifications", &note));
        assert!(!is_on_screen("/message/desk", &note));
        let chat = about(r#"{"category":"note","noteId":"n1","chatWith":"desk"}"#);
        assert!(is_on_screen("/message/desk", &chat));
        assert!(!is_on_screen("/message/laptop", &chat));
        assert!(!is_on_screen("/message", &chat));
        let session = about(r#"{"category":"agents","sessionId":"s1"}"#);
        assert!(is_on_screen("/agents/s1", &session));
        assert!(!is_on_screen("/", &session));
        let request = about(r#"{"category":"agents","approvalId":"q1"}"#);
        assert!(is_on_screen("/message", &request));
        assert!(!is_on_screen("/", &about(r#"{"category":"received"}"#)));

        let command = about(r#"{"category":"jobs","jobId":"j1"}"#);
        assert!(is_on_screen("/jobs/j1", &command) && is_on_screen("/crons", &command));
        let rule = about(r#"{"category":"rules","ruleId":"r1"}"#);
        assert!(is_on_screen("/rules/r1", &rule) && is_on_screen("/crons", &rule));
        assert!(!is_on_screen("/devices", &rule));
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
