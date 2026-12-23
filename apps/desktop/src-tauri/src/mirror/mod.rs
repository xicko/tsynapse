mod reader;

#[cfg(not(windows))]
#[path = "elsewhere.rs"]
mod system;
#[cfg(windows)]
#[path = "windows.rs"]
mod system;

pub use system::prove;

use std::{
    env,
    ffi::OsStr,
    io::{self, Read},
    path::PathBuf,
    process::ExitCode,
    sync::mpsc::{Receiver, RecvTimeoutError, channel},
    thread,
    time::Duration,
};

const READ: &str = "read-notifications";
const PAUSE: Duration = Duration::from_secs(5);

pub fn is_asked_for(arguments: impl IntoIterator<Item = impl AsRef<OsStr>>) -> bool {
    arguments
        .into_iter()
        .nth(1)
        .is_some_and(|argument| argument.as_ref() == READ)
}

pub fn read_aloud() -> ExitCode {
    let input = watch_for_the_end(io::stdin());
    let read = system::open().and_then(|mut source| {
        reader::follow(&mut source, &mut io::stdout().lock(), || goes_on(&input))
    });
    match read {
        Ok(()) => ExitCode::SUCCESS,
        Err(reason) => {
            eprintln!("{reason}");
            ExitCode::FAILURE
        }
    }
}

pub fn program() -> Option<PathBuf> {
    env::current_exe().ok()
}

fn watch_for_the_end(mut input: impl Read + Send + 'static) -> Receiver<()> {
    let (sender, ended) = channel();
    thread::spawn(move || {
        let _ = io::copy(&mut input, &mut io::sink());
        drop(sender);
    });
    ended
}

fn goes_on(ended: &Receiver<()>) -> bool {
    ended.recv_timeout(PAUSE) == Err(RecvTimeoutError::Timeout)
}

#[cfg(test)]
mod tests {
    use std::io::pipe;

    use super::*;

    #[test]
    fn only_the_node_starts_the_app_as_a_reader() {
        assert!(is_asked_for(["tsynapse", READ]));
        for arguments in [
            &["tsynapse"][..],
            &["tsynapse", "--hidden"],
            &["tsynapse", "--hidden", READ],
            &[READ],
            &[],
        ] {
            assert!(!is_asked_for(arguments), "{arguments:?}");
        }
    }

    #[test]
    fn the_reader_ends_with_its_input() {
        let (input, output) = pipe().unwrap();
        let ended = watch_for_the_end(input);
        assert_eq!(
            ended.recv_timeout(Duration::from_millis(50)),
            Err(RecvTimeoutError::Timeout)
        );
        drop(output);
        assert!(!goes_on(&ended));
    }
}
