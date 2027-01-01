use std::borrow::Cow;

use nokhwa_bindings_windows::wmf::{MediaFoundationDevice, query_media_foundation_descriptors};
use nokhwa_core::{
    error::NokhwaError,
    types::{CameraFormat, FrameFormat},
};

use super::{End, reason};

pub const READABLE: &[FrameFormat] = &[FrameFormat::MJPEG, FrameFormat::NV12, FrameFormat::YUYV];
pub const IN_USE: &[&str] = &["0xC00D3704", "0xC00D3EA3"];
pub const UNPLUGGED: &[&str] = &["Not Found", "0xC00D3EA2"];
pub const NOT_ALLOWED: &[&str] = &["0x80070005"];

const ANY_RATE: u32 = 0;
const USUAL_SIZES: [(u32, u32); 12] = [
    (3840, 2160),
    (2560, 1440),
    (1920, 1080),
    (1600, 1200),
    (1280, 960),
    (1280, 720),
    (1024, 768),
    (960, 540),
    (800, 600),
    (640, 480),
    (640, 360),
    (320, 240),
];

fn plug(id: &str) -> &str {
    id.rsplit_once('#').map_or(id, |(plug, _)| plug)
}

fn formats(device: &mut MediaFoundationDevice) -> Result<Vec<CameraFormat>, NokhwaError> {
    let mut formats = device.compatible_format_list()?;
    let now = device.format_refreshed().ok().map(|format| {
        let size = format.resolution();
        (size.width(), size.height())
    });
    for (width, height) in USUAL_SIZES.into_iter().chain(now) {
        let any_rate = |kind: &FrameFormat| CameraFormat::new_from(width, height, *kind, ANY_RATE);
        formats.extend(READABLE.iter().map(any_rate));
    }
    Ok(formats)
}

pub struct Source(MediaFoundationDevice);

impl Source {
    pub fn open(
        id: &str,
        choose: impl FnOnce(Vec<CameraFormat>) -> Vec<CameraFormat>,
    ) -> Result<(Self, CameraFormat), NokhwaError> {
        let index = query_media_foundation_descriptors()?
            .iter()
            .find(|camera| plug(&camera.misc()).eq_ignore_ascii_case(plug(id)))
            .map(|camera| camera.index().clone())
            .ok_or_else(|| NokhwaError::OpenDeviceError(id.into(), UNPLUGGED[0].into()))?;
        let mut device = MediaFoundationDevice::new(index)?;
        let mut last = NokhwaError::GeneralError("no format of it can be read".into());
        for format in choose(formats(&mut device)?) {
            match device.set_format(format) {
                Ok(()) => {
                    device.start_stream()?;
                    return Ok((Self(device), format));
                }
                Err(error) if reason(&error) == End::Other => last = error,
                Err(error) => return Err(error),
            }
        }
        Err(last)
    }

    pub fn look(&mut self) -> Result<Vec<u8>, NokhwaError> {
        self.0.raw_bytes().map(|(data, _)| Cow::into_owned(data))
    }
}
