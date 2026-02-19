# brainwaves-capture-flutter

Flutter capture app for BrainWaves.

## What is implemented

- Platform channel bridge scaffold for NeuroSky capture:
  - `MethodChannel`: `brainwaves/neurosky`
  - `EventChannel`: `brainwaves/neurosky_stream`
- Session streaming lifecycle:
  - connect -> stream -> enqueue -> periodic sync
- Offline queue persistence in secure storage.
- API sync to `api-gateway` endpoint `/v1/events/raw`.

## Important files

- `lib/main.dart`
- `lib/services/capture_service.dart`
- `lib/services/sync_service.dart`
- `android/app/src/main/kotlin/com/brainwaves/capture/NeuroSkyBridgePlugin.kt`

## Next integration step (real NeuroSky SDK)

Replace the synthetic sample loop in `NeuroSkyBridgePlugin.kt` with real callbacks from the Android NeuroSky SDK adapter and map those packets to Flutter event payloads.
