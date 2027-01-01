use std::{
    env,
    ffi::OsStr,
    io::{self, BufRead, Write},
    process::ExitCode,
    sync::mpsc::{Receiver, RecvTimeoutError, SyncSender, sync_channel},
    thread,
    time::{Duration, Instant},
};

use tokio::process::Command;

use super::{
    picture::Picture,
    talk::{End, Said, Wish},
};

const READ: &str = "read-camera";
const STALLED: Duration = Duration::from_secs(9);
const EARLY: u32 = 10;

pub trait Lens: Sized {
    fn open(wish: &Wish) -> Result<Self, End>;
    fn look(&mut self) -> Result<Option<Picture>, End>;
}

enum Event {
    Opened,
    Seen(Picture),
    Ended(End),
    Over,
}

pub fn is_asked_for(arguments: impl IntoIterator<Item = impl AsRef<OsStr>>) -> bool {
    arguments
        .into_iter()
        .nth(1)
        .is_some_and(|argument| argument.as_ref() == READ)
}

pub fn command() -> io::Result<Command> {
    let mut command = Command::new(env::current_exe()?);
    command.arg(READ);
    Ok(command)
}

pub fn read<L: Lens + 'static>() -> ExitCode {
    let read = read_from::<L>(io::BufReader::new(io::stdin()), &mut io::stdout().lock());
    if let Err(reason) = read {
        eprintln!("{reason}");
        return ExitCode::FAILURE;
    }
    ExitCode::SUCCESS
}

fn read_from<L: Lens + 'static>(
    mut input: impl BufRead + Send + 'static,
    output: &mut impl Write,
) -> io::Result<()> {
    let mut line = String::new();
    input.read_line(&mut line)?;
    let wish: Wish = serde_json::from_str(&line)?;
    let number = wish.number;
    let (events, seen) = sync_channel(0);
    let over = events.clone();
    thread::spawn(move || {
        let _ = io::copy(&mut input, &mut io::sink());
        let _ = over.send(Event::Over);
    });
    thread::spawn(move || {
        if let Err(end) = look_through::<L>(&wish, &events) {
            let _ = events.send(Event::Ended(end));
        }
    });
    give(number, &seen, output)
}

fn look_through<L: Lens>(wish: &Wish, events: &SyncSender<Event>) -> Result<(), End> {
    let mut lens = L::open(wish)?;
    let first = loop {
        if let Some(picture) = lens.look()? {
            break picture;
        }
    };
    for event in [Event::Opened, Event::Seen(first)] {
        if events.send(event).is_err() {
            return Ok(());
        }
    }
    let between = Duration::from_secs(1) / wish.frames_per_second.max(1);
    let between = between.saturating_sub(between / EARLY);
    let mut given = Instant::now();
    loop {
        let Some(picture) = lens.look()? else {
            continue;
        };
        if given.elapsed() >= between && events.try_send(Event::Seen(picture)).is_ok() {
            given = Instant::now();
        }
    }
}

fn give(number: u32, seen: &Receiver<Event>, output: &mut impl Write) -> io::Result<()> {
    loop {
        let why = match seen.recv_timeout(STALLED) {
            Ok(Event::Opened) => {
                say(output, &Said::Opened(number))?;
                continue;
            }
            Ok(Event::Seen(picture)) => {
                write(output, &picture.head(number), picture.data())?;
                continue;
            }
            Ok(Event::Over) => return Ok(()),
            Ok(Event::Ended(why)) => why,
            Err(RecvTimeoutError::Timeout | RecvTimeoutError::Disconnected) => End::Other,
        };
        return say(output, &Said::Ended { number, why });
    }
}

fn say(output: &mut impl Write, said: &Said) -> io::Result<()> {
    write(output, &serde_json::to_vec(said)?, &[])
}

fn write(output: &mut impl Write, head: &[u8], rest: &[u8]) -> io::Result<()> {
    let length = u32::try_from(head.len() + rest.len()).map_err(io::Error::other)?;
    output.write_all(&length.to_be_bytes())?;
    output.write_all(head)?;
    output.write_all(rest)?;
    output.flush()
}

#[cfg(test)]
mod tests {
    use std::io::{BufReader, PipeWriter, Read, pipe};

    use super::*;
    use crate::camera::made_up::{MadeUp, list};

    fn start(camera: usize, longest_side: u32) -> (PipeWriter, impl Read) {
        let (input, mut told) = pipe().unwrap();
        let (heard, mut output) = pipe().unwrap();
        thread::spawn(move || read_from::<MadeUp>(BufReader::new(input), &mut output));
        let wish = Wish {
            number: 7,
            camera_id: list().cameras[camera].id.clone(),
            longest_side,
            frames_per_second: 20,
        };
        writeln!(told, "{}", serde_json::to_string(&wish).unwrap()).unwrap();
        (told, heard)
    }

    fn next(heard: &mut impl Read) -> Option<Vec<u8>> {
        let mut length = [0; 4];
        heard.read_exact(&mut length).ok()?;
        let mut given = vec![0; u32::from_be_bytes(length) as usize];
        heard.read_exact(&mut given).unwrap();
        Some(given)
    }

    #[test]
    fn only_the_app_starts_itself_as_a_reader() {
        assert!(is_asked_for(["tsynapse", READ]));
        for arguments in [&["tsynapse"][..], &["tsynapse", "--hidden", READ], &[READ]] {
            assert!(!is_asked_for(arguments), "{arguments:?}");
        }
    }

    #[test]
    fn a_camera_gives_pictures_until_the_app_lets_go() {
        let (told, mut heard) = start(0, 640);
        assert_eq!(next(&mut heard).unwrap(), br#"{"opened":7}"#);
        for _ in 0..3 {
            let picture = next(&mut heard).unwrap();
            assert_eq!(picture[..8], *b"YUYV\x00\x00\x00\x07");
            assert_eq!(picture.len(), 16 + 640 * 360 * 2);
        }
        drop(told);
        while next(&mut heard).is_some() {}
    }

    #[test]
    fn a_camera_that_gives_no_first_picture_was_never_open() {
        for camera in [1, 2] {
            let (_told, mut heard) = start(camera, 640);
            assert_eq!(
                next(&mut heard).unwrap(),
                br#"{"ended":{"number":7,"why":"in-use"}}"#
            );
            assert_eq!(next(&mut heard), None);
        }
    }
}
