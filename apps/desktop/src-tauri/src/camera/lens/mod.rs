#[cfg_attr(target_os = "macos", path = "mac.rs")]
#[cfg_attr(windows, path = "windows.rs")]
mod system;

use nokhwa_core::{
    error::NokhwaError,
    types::{CameraFormat, FrameFormat},
};

use self::system::{IN_USE, NOT_ALLOWED, READABLE, Source, UNPLUGGED};
use super::{
    picture::{Format, Picture},
    reader::Lens,
    talk::{End, Wish},
};

pub struct Nokhwa {
    source: Source,
    given: CameraFormat,
}

impl Lens for Nokhwa {
    fn open(wish: &Wish) -> Result<Self, End> {
        let opened = Source::open(&wish.camera_id, |formats| best_first(formats, wish));
        let (source, given) = opened.map_err(|error| {
            eprintln!("the camera did not open: {error}");
            reason(&error)
        })?;
        Ok(Self { source, given })
    }

    fn look(&mut self) -> Result<Option<Picture>, End> {
        let data = self.source.look().map_err(|error| {
            eprintln!("the camera gives no picture: {error}");
            reason(&error)
        })?;
        let size = self.given.resolution();
        Ok(format_of(self.given)
            .and_then(|format| Picture::taken(format, size.width(), size.height(), data)))
    }
}

fn best_first(mut formats: Vec<CameraFormat>, wish: &Wish) -> Vec<CameraFormat> {
    formats.retain(|format| {
        let size = format.resolution();
        READABLE.contains(&format.format())
            && format_of(*format).is_some_and(|known| known.fits(size.width(), size.height()))
    });
    formats.sort_by_key(|format| {
        let size = format.resolution();
        let longest = size.width().max(size.height());
        (
            longest < wish.longest_side,
            format.frame_rate() < wish.frames_per_second,
            longest.abs_diff(wish.longest_side),
            READABLE.iter().position(|kind| *kind == format.format()),
            format.frame_rate().abs_diff(wish.frames_per_second),
        )
    });
    formats.dedup();
    formats
}

fn format_of(format: CameraFormat) -> Option<Format> {
    match format.format() {
        FrameFormat::MJPEG => Some(Format::Mjpeg),
        FrameFormat::YUYV => Some(Format::Yuyv),
        FrameFormat::NV12 => Some(Format::Nv12),
        _ => None,
    }
}

fn reason(error: &NokhwaError) -> End {
    let text = error.to_string();
    let says = |signs: &[&str]| signs.iter().any(|sign| text.contains(sign));
    if says(IN_USE) {
        End::InUse
    } else if says(UNPLUGGED) {
        End::Unplugged
    } else if says(NOT_ALLOWED) {
        End::NotAllowed
    } else {
        End::Other
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn wish(longest_side: u32) -> Wish {
        Wish {
            number: 1,
            camera_id: "one".into(),
            longest_side,
            frames_per_second: 10,
        }
    }

    #[test]
    fn the_smallest_picture_that_is_large_enough_comes_first() {
        let format =
            |width, height, rate| CameraFormat::new_from(width, height, FrameFormat::YUYV, rate);
        let formats = [
            format(1920, 1080, 30),
            format(320, 240, 30),
            format(640, 480, 5),
            format(640, 480, 30),
            format(641, 480, 30),
            format(4096, 2304, 30),
            CameraFormat::new_from(640, 360, FrameFormat::GRAY, 30),
        ];
        let sizes = |wanted| {
            best_first(formats.to_vec(), &wish(wanted))
                .iter()
                .map(|format| (format.resolution().width(), format.frame_rate()))
                .collect::<Vec<_>>()
        };
        assert_eq!(sizes(640), [(640, 30), (1920, 30), (640, 5), (320, 30)]);
        assert_eq!(sizes(1280), [(1920, 30), (640, 30), (320, 30), (640, 5)]);
    }

    #[test]
    fn a_picture_without_a_known_rate_is_tried_after_the_others() {
        let format = |width, rate| CameraFormat::new_from(width, 480, FrameFormat::YUYV, rate);
        let formats = vec![
            format(320, 0),
            format(1280, 0),
            format(640, 0),
            format(1920, 30),
        ];
        let sizes: Vec<_> = best_first(formats, &wish(640))
            .iter()
            .map(|format| format.resolution().width())
            .collect();
        assert_eq!(sizes, [1920, 640, 1280, 320]);
    }

    #[test]
    fn a_camera_of_another_program_is_named_so() {
        let refused = |sign: &str| reason(&NokhwaError::GeneralError(format!("x: {sign} (y)")));
        for sign in IN_USE {
            assert_eq!(refused(sign), End::InUse);
        }
        assert_eq!(refused(UNPLUGGED[0]), End::Unplugged);
        assert_eq!(refused("something new"), End::Other);
    }
}
