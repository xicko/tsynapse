use std::borrow::Cow;

use nokhwa_bindings_windows::wmf::{MediaFoundationDevice, query_media_foundation_descriptors};
use nokhwa_core::{
    error::NokhwaError,
    types::{CameraFormat, FrameFormat},
};

pub const READABLE: &[FrameFormat] = &[FrameFormat::MJPEG, FrameFormat::NV12, FrameFormat::YUYV];
pub const IN_USE: &[&str] = &["0xC00D3704"];
pub const UNPLUGGED: &[&str] = &["Not Found", "0xC00D3EA2"];
pub const NOT_ALLOWED: &[&str] = &["0x80070005"];

fn plug(id: &str) -> &str {
    id.rsplit_once('#').map_or(id, |(plug, _)| plug)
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
        for format in choose(device.compatible_format_list()?) {
            match device.set_format(format) {
                Ok(()) => {
                    device.start_stream()?;
                    return Ok((Self(device), format));
                }
                Err(error) => last = error,
            }
        }
        Err(last)
    }

    pub fn look(&mut self) -> Result<Vec<u8>, NokhwaError> {
        self.0.raw_bytes().map(|(data, _)| Cow::into_owned(data))
    }
}
