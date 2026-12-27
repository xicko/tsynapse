use tauri::{AppHandle, Manager, async_runtime::spawn_blocking};

use super::Updates;
use crate::{
    click::{self, Answer},
    window,
    words::{Update, words},
};

pub fn ask(app: &AppHandle, release: &str, is_by_itself: bool) {
    let words = &words().update;
    let (app, body) = (app.clone(), body(words, release, is_by_itself));
    spawn_blocking(
        move || match click::ask(&app, words.title, &body, words.now, words.later) {
            Ok(answer) => follow(&app, answer),
            Err(error) => log::error!("the question about the update could not be shown: {error}"),
        },
    );
}

fn follow(app: &AppHandle, answer: Answer) {
    let updates = app.state::<Updates>();
    match answer {
        Answer::Yes => updates.install(),
        Answer::No => updates.later(),
        Answer::Open => window::show(app),
        Answer::Nothing => {}
    }
}

fn body(words: &Update, release: &str, is_by_itself: bool) -> String {
    let say = if is_by_itself {
        words.ready
    } else {
        words.on_hub
    };
    say(release)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::words::Language;

    #[test]
    fn the_question_says_what_happens_without_an_answer() {
        let words = &Language::English.words().update;
        assert!(body(words, "two", true).contains("Without an answer it is installed"));
        assert_eq!(body(words, "two", false), "Version two is on your hub.");
    }
}
