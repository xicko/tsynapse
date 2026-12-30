package expo.modules.tsynapsenative.camera

import android.content.Context
import expo.modules.tsynapsenative.battery.Battery
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.shelves.ShelfDelivery
import expo.modules.tsynapsenative.shelves.ShelfSender
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.transfers.FileApi

internal fun cameraPhotosOf(
  context: Context,
  database: ServiceDatabase,
  tailnetGuard: TailnetGuard,
  hub: HubLink,
  hubUrl: () -> String?,
  isMetered: () -> Boolean,
  watch: CameraWatch,
) = CameraPhotos(
  memory = CameraMemory(database),
  roll = CameraRoll(context.contentResolver),
  delivery = ShelfDelivery(ShelfSender(FileApi(tailnetGuard), Documents.ofThePhotos(context)), hub, waitsForWifi = { isMetered() }),
  phone = PhoneNow(
    access = { PhotoAccess.of(context) },
    rollState = { CameraRoll.state(context) },
    isMetered = isMetered,
    isCharging = { Battery.measure(context)?.charging == true },
  ),
  hubUrl = hubUrl,
  watch = watch,
)
